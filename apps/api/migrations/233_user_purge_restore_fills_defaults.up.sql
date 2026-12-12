-- 233: restoring a purge fills the columns added since it with their defaults.
--
-- user_purge_restore (migration 120) re-inserts a deleted row through
-- jsonb_populate_record(NULL::tbl, row_data), which gives NULL for every
-- column the archived row lacks. Columns added after the purge are such
-- columns, and a NOT NULL one aborts the restore. Migrations 195 to 232 added
-- 29 NOT NULL columns with defaults and none patched the archive, so each of
-- them left the purges of the 30 days before it (the archive's retention)
-- unrestorable: topic.ai_summary_drift (217, 2026-11-06) did it for every
-- purge that deleted a topic, and topic_poll_option.position (232) would do
-- it again for every purge that deleted a poll.
--
-- A deleted row is now read over the column defaults, so a key missing from
-- the archive takes the value a new row would get. Keys the archive has win.
-- Serial and identity defaults are left out: every archived row carries its
-- id, and evaluating nextval would only burn sequence values.
--
-- Existing rows: none are read or written; only the function is replaced.

CREATE OR REPLACE FUNCTION user_purge_restore(p_purge_id uuid)
RETURNS TABLE (table_name text, operation text, archived bigint, restored bigint)
LANGUAGE plpgsql AS $$
#variable_conflict use_column
DECLARE
    r        record;
    k        text;
    fk       record;
    v_pk     text;
    v_pks    jsonb := '{}';
    v_fills  jsonb := '{}';
    v_cols   text;
    v_n      bigint;
    v_done   boolean;
    v_report jsonb := '{}';
    v_key    text;
    v_role   text := current_setting('session_replication_role');
BEGIN
    PERFORM 1 FROM public.user_purge_archive a
      WHERE a.purge_id = p_purge_id AND a.restored_at IS NULL
      FOR UPDATE;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'user_purge_restore: purge % has no unrestored archive rows', p_purge_id;
    END IF;

    -- Triggers stay off: re-inserting a topic would make feed_sync_topic mint a
    -- second feed row next to the archived one. Foreign keys are off too, and
    -- checked explicitly below.
    PERFORM set_config('session_replication_role', 'replica', true);

    FOR r IN
        SELECT a.id, a.table_name AS tbl, a.operation AS op, a.row_pk, a.row_data, a.new_values
          FROM public.user_purge_archive a
         WHERE a.purge_id = p_purge_id AND a.restored_at IS NULL
         ORDER BY a.id DESC
    LOOP
        IF NOT v_pks ? r.tbl THEN
            SELECT string_agg(format('c.%1$I = (jsonb_populate_record(NULL::public.%2$I, $3)).%1$I', a.attname, r.tbl), ' AND ')
              INTO v_pk
              FROM pg_index i
              JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY (i.indkey)
             WHERE i.indrelid = format('public.%I', r.tbl)::regclass AND i.indisprimary;
            v_pks := v_pks || jsonb_build_object(r.tbl, v_pk);
        END IF;
        v_pk := v_pks ->> r.tbl;

        IF r.op = 'delete' AND NOT v_fills ? r.tbl THEN
            SELECT string_agg(format('%s AS %I', pg_get_expr(d.adbin, d.adrelid), a.attname), ', ')
              INTO v_cols
              FROM pg_attribute a
              JOIN pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
             WHERE a.attrelid = format('public.%I', r.tbl)::regclass
               AND a.attnum > 0 AND NOT a.attisdropped
               AND a.attgenerated = '' AND a.attidentity = ''
               AND pg_get_expr(d.adbin, d.adrelid) NOT LIKE 'nextval(%';
            EXECUTE format('SELECT coalesce((SELECT to_jsonb(x) FROM (SELECT %s) x), ''{}'')', coalesce(v_cols, ''))
              INTO v_cols;
            v_fills := v_fills || jsonb_build_object(r.tbl, v_cols::jsonb);
        END IF;

        IF r.op = 'delete' THEN
            EXECUTE format(
                'INSERT INTO public.%1$I SELECT p.* FROM jsonb_populate_record(NULL::public.%1$I, $1) p
                 ON CONFLICT DO NOTHING', r.tbl)
              USING (v_fills -> r.tbl) || r.row_data;
            GET DIAGNOSTICS v_n = ROW_COUNT;
            v_done := v_n = 1;
        ELSIF r.op = 'insert' THEN
            EXECUTE format('DELETE FROM public.%1$I c WHERE %2$s', r.tbl, v_pk)
              USING NULL::jsonb, NULL::jsonb, r.row_pk;
            GET DIAGNOSTICS v_n = ROW_COUNT;
            v_done := v_n = 1;
        ELSE
            v_done := true;
            FOR k IN SELECT jsonb_object_keys(r.new_values) LOOP
                -- A counter gets back what the purge took off it, so likes
                -- added since the purge survive the restore.
                IF k ~ '_(count|sum)$'
                   AND jsonb_typeof(r.row_data -> k) = 'number'
                   AND jsonb_typeof(r.new_values -> k) = 'number' THEN
                    EXECUTE format(
                        'UPDATE public.%1$I c SET %2$I = c.%2$I
                             + (jsonb_populate_record(NULL::public.%1$I, $1)).%2$I
                             - (jsonb_populate_record(NULL::public.%1$I, $2)).%2$I
                          WHERE %3$s', r.tbl, k, v_pk)
                      USING r.row_data, r.new_values, r.row_pk;
                ELSE
                    EXECUTE format(
                        'UPDATE public.%1$I c SET %2$I = (jsonb_populate_record(NULL::public.%1$I, $1)).%2$I
                          WHERE %3$s
                            AND c.%2$I IS NOT DISTINCT FROM (jsonb_populate_record(NULL::public.%1$I, $2)).%2$I',
                        r.tbl, k, v_pk)
                      USING r.row_data, r.new_values, r.row_pk;
                END IF;
                GET DIAGNOSTICS v_n = ROW_COUNT;
                IF v_n = 0 THEN
                    v_done := false;
                END IF;
            END LOOP;
        END IF;

        v_key := r.tbl || '|' || r.op;
        v_report := jsonb_set(v_report, ARRAY[v_key], jsonb_build_array(
            coalesce((v_report -> v_key ->> 0)::bigint, 0) + 1,
            coalesce((v_report -> v_key ->> 1)::bigint, 0) + CASE WHEN v_done THEN 1 ELSE 0 END));
    END LOOP;

    PERFORM set_config('session_replication_role', v_role, true);

    FOR fk IN
        SELECT DISTINCT a.table_name AS child, c.conname,
               c.confrelid::regclass::text AS parent,
               (SELECT string_agg(format('x.%I IS NOT NULL', ca.attname), ' AND ' ORDER BY u.i)
                  FROM unnest(c.conkey) WITH ORDINALITY u(att, i)
                  JOIN pg_attribute ca ON ca.attrelid = c.conrelid AND ca.attnum = u.att) AS present,
               (SELECT string_agg(format('p.%I = x.%I', pa.attname, ca.attname), ' AND ' ORDER BY u.i)
                  FROM unnest(c.conkey, c.confkey) WITH ORDINALITY u(att, patt, i)
                  JOIN pg_attribute ca ON ca.attrelid = c.conrelid AND ca.attnum = u.att
                  JOIN pg_attribute pa ON pa.attrelid = c.confrelid AND pa.attnum = u.patt) AS matches
          FROM public.user_purge_archive a
          JOIN pg_constraint c ON c.conrelid = format('public.%I', a.table_name)::regclass AND c.contype = 'f'
         WHERE a.purge_id = p_purge_id AND a.restored_at IS NULL AND a.operation IN ('delete', 'update')
    LOOP
        SELECT string_agg(format('x.%1$I = (jsonb_populate_record(NULL::public.%2$I, a.row_pk)).%1$I', ka.attname, fk.child), ' AND ')
          INTO v_pk
          FROM pg_index i
          JOIN pg_attribute ka ON ka.attrelid = i.indrelid AND ka.attnum = ANY (i.indkey)
         WHERE i.indrelid = format('public.%I', fk.child)::regclass AND i.indisprimary;
        EXECUTE format(
            'SELECT count(*) FROM public.user_purge_archive a
               JOIN public.%1$I x ON %2$s
              WHERE a.purge_id = $1 AND a.restored_at IS NULL AND a.table_name = %1$L
                AND a.operation IN (''delete'', ''update'')
                AND %3$s
                AND NOT EXISTS (SELECT 1 FROM %4$s p WHERE %5$s)',
            fk.child, v_pk, fk.present, fk.parent, fk.matches)
          INTO v_n USING p_purge_id;
        IF v_n > 0 THEN
            RAISE EXCEPTION 'user_purge_restore: % restored % rows point at a missing % row (constraint %); nothing was restored',
                v_n, fk.child, fk.parent, fk.conname;
        END IF;
    END LOOP;

    UPDATE public.user_purge_archive a SET restored_at = now()
     WHERE a.purge_id = p_purge_id AND a.restored_at IS NULL;

    RETURN QUERY
        SELECT split_part(e.key, '|', 1), split_part(e.key, '|', 2),
               (e.value ->> 0)::bigint, (e.value ->> 1)::bigint
          FROM jsonb_each(v_report) e
         ORDER BY 1, 2;
END $$;

