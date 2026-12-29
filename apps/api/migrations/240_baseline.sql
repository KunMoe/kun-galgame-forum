-- The schema as production had it at migration 240, on 2026-12-29.
--
-- Migrations 000 to 240 of the runner goose replaced could no longer build a
-- database from nothing: five were held back for an account migration long
-- finished, 018 to 092 had to run again after them, and 053 and 069 failed on the
-- first pass. Their files are in git at 04357bdf0. The rows at the end are what
-- they seeded.
--
-- A database that already has them never runs this file: the ledger is copied
-- (internal/infrastructure/database/migrate.go).

-- +goose Up
SET LOCAL check_function_bodies = false;

CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public;

-- +goose StatementBegin
CREATE FUNCTION public.activity_push_enqueue() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        INSERT INTO activity_push_queue (type, source_id)
        VALUES (NEW.type, NEW.source_id)
        ON CONFLICT (type, source_id) DO UPDATE SET enqueued = clock_timestamp();
        RETURN NEW;
    END IF;
    IF TG_OP = 'UPDATE' THEN
        INSERT INTO activity_push_queue (type, source_id)
        VALUES (NEW.type, NEW.source_id)
        ON CONFLICT (type, source_id) DO UPDATE SET enqueued = clock_timestamp();
        IF NEW.type IS DISTINCT FROM OLD.type OR NEW.source_id IS DISTINCT FROM OLD.source_id THEN
            INSERT INTO activity_push_queue (type, source_id)
            VALUES (OLD.type, OLD.source_id)
            ON CONFLICT (type, source_id) DO UPDATE SET enqueued = clock_timestamp();
        END IF;
        RETURN NEW;
    END IF;
    INSERT INTO activity_push_queue (type, source_id)
    VALUES (OLD.type, OLD.source_id)
    ON CONFLICT (type, source_id) DO UPDATE SET enqueued = clock_timestamp();
    RETURN OLD;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.anchor_presentation_enqueue(p_kind smallint, p_id text) RETURNS void
    LANGUAGE plpgsql
    AS $$
BEGIN
    INSERT INTO anchor_presentation_queue (anchor_kind, anchor_id)
    VALUES (p_kind, p_id)
    ON CONFLICT (anchor_kind, anchor_id) DO UPDATE SET enqueued = clock_timestamp();
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.anchor_presentation_enqueue_work_children(p_work_id integer) RETURNS void
    LANGUAGE plpgsql
    AS $_$
BEGIN
    PERFORM anchor_presentation_enqueue(2::smallint, 'resource:' || r.id)
    FROM galgame_resource r WHERE r.work_id = p_work_id;
    PERFORM anchor_presentation_enqueue(2::smallint, 'rating:' || r.id)
    FROM galgame_rating r WHERE r.work_id = p_work_id;
    PERFORM anchor_presentation_enqueue(2::smallint, 'quiz:' || q.quiz_id)
    FROM galgame_quiz_galgame q WHERE q.work_id = p_work_id;
    PERFORM anchor_presentation_enqueue(2::smallint, 'walkthrough:' || w.id)
    FROM (
        SELECT DISTINCT substring(fa.link FROM '^/galgame-walkthrough/([0-9]{1,18})$') AS id
        FROM feed_activity fa
        WHERE fa.type = 'GALGAME_WALKTHROUGH_COMMENT_CREATION' AND fa.work_id = p_work_id
    ) w WHERE w.id IS NOT NULL;
END;
$_$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.anchor_presentation_on_feed_activity() RETURNS trigger
    LANGUAGE plpgsql
    AS $_$
DECLARE
    walkthrough_id text;
BEGIN
    IF NEW.type = 'GALGAME_COMMENT_CREATION' AND NEW.work_id > 0 THEN
        PERFORM anchor_presentation_enqueue(1::smallint, NEW.work_id::text);
    ELSIF NEW.type = 'GALGAME_WALKTHROUGH_COMMENT_CREATION' THEN
        walkthrough_id := substring(NEW.link FROM '^/galgame-walkthrough/([0-9]{1,18})$');
        IF walkthrough_id IS NOT NULL THEN
            PERFORM anchor_presentation_enqueue(2::smallint, 'walkthrough:' || walkthrough_id);
        END IF;
    END IF;
    RETURN NEW;
END;
$_$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.anchor_presentation_on_galgame() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        PERFORM anchor_presentation_enqueue(1::smallint, NEW.id::text);
        RETURN NEW;
    END IF;
    IF TG_OP = 'DELETE' THEN
        PERFORM anchor_presentation_enqueue(1::smallint, OLD.id::text);
        PERFORM anchor_presentation_enqueue_work_children(OLD.id);
        RETURN OLD;
    END IF;
    IF NEW.id IS DISTINCT FROM OLD.id
       OR NEW.published IS DISTINCT FROM OLD.published
       OR NEW.content_limit IS DISTINCT FROM OLD.content_limit
       OR NEW.catalog_rendered IS DISTINCT FROM OLD.catalog_rendered THEN
        PERFORM anchor_presentation_enqueue(1::smallint, NEW.id::text);
        PERFORM anchor_presentation_enqueue_work_children(NEW.id);
        IF NEW.id IS DISTINCT FROM OLD.id THEN
            PERFORM anchor_presentation_enqueue(1::smallint, OLD.id::text);
            PERFORM anchor_presentation_enqueue_work_children(OLD.id);
        END IF;
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.anchor_presentation_on_galgame_quiz() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        PERFORM anchor_presentation_enqueue(2::smallint, 'quiz:' || NEW.id);
        RETURN NEW;
    END IF;
    IF TG_OP = 'DELETE' THEN
        PERFORM anchor_presentation_enqueue(2::smallint, 'quiz:' || OLD.id);
        RETURN OLD;
    END IF;
    IF NEW.id IS DISTINCT FROM OLD.id
       OR NEW.question IS DISTINCT FROM OLD.question
       OR NEW.hide_galgame IS DISTINCT FROM OLD.hide_galgame
       OR NEW.user_id IS DISTINCT FROM OLD.user_id THEN
        PERFORM anchor_presentation_enqueue(2::smallint, 'quiz:' || NEW.id);
        IF NEW.id IS DISTINCT FROM OLD.id THEN
            PERFORM anchor_presentation_enqueue(2::smallint, 'quiz:' || OLD.id);
        END IF;
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.anchor_presentation_on_galgame_quiz_galgame() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        PERFORM anchor_presentation_enqueue(2::smallint, 'quiz:' || NEW.quiz_id);
        RETURN NEW;
    END IF;
    IF TG_OP = 'UPDATE' THEN
        PERFORM anchor_presentation_enqueue(2::smallint, 'quiz:' || NEW.quiz_id);
        PERFORM anchor_presentation_enqueue(2::smallint, 'quiz:' || OLD.quiz_id);
        RETURN NEW;
    END IF;
    PERFORM anchor_presentation_enqueue(2::smallint, 'quiz:' || OLD.quiz_id);
    RETURN OLD;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.anchor_presentation_on_galgame_rating() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        PERFORM anchor_presentation_enqueue(2::smallint, 'rating:' || NEW.id);
        RETURN NEW;
    END IF;
    IF TG_OP = 'DELETE' THEN
        PERFORM anchor_presentation_enqueue(2::smallint, 'rating:' || OLD.id);
        RETURN OLD;
    END IF;
    IF NEW.id IS DISTINCT FROM OLD.id
       OR NEW.work_id IS DISTINCT FROM OLD.work_id
       OR NEW.user_id IS DISTINCT FROM OLD.user_id THEN
        PERFORM anchor_presentation_enqueue(2::smallint, 'rating:' || NEW.id);
        IF NEW.id IS DISTINCT FROM OLD.id THEN
            PERFORM anchor_presentation_enqueue(2::smallint, 'rating:' || OLD.id);
        END IF;
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.anchor_presentation_on_galgame_resource() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        PERFORM anchor_presentation_enqueue(2::smallint, 'resource:' || NEW.id);
        RETURN NEW;
    END IF;
    IF TG_OP = 'DELETE' THEN
        PERFORM anchor_presentation_enqueue(2::smallint, 'resource:' || OLD.id);
        RETURN OLD;
    END IF;
    IF NEW.id IS DISTINCT FROM OLD.id
       OR NEW.work_id IS DISTINCT FROM OLD.work_id
       OR NEW.user_id IS DISTINCT FROM OLD.user_id THEN
        PERFORM anchor_presentation_enqueue(2::smallint, 'resource:' || NEW.id);
        IF NEW.id IS DISTINCT FROM OLD.id THEN
            PERFORM anchor_presentation_enqueue(2::smallint, 'resource:' || OLD.id);
        END IF;
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.anchor_presentation_on_galgame_toolset() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        PERFORM anchor_presentation_enqueue(2::smallint, 'toolset:' || NEW.id);
        RETURN NEW;
    END IF;
    IF TG_OP = 'DELETE' THEN
        PERFORM anchor_presentation_enqueue(2::smallint, 'toolset:' || OLD.id);
        RETURN OLD;
    END IF;
    IF NEW.id IS DISTINCT FROM OLD.id
       OR NEW.name IS DISTINCT FROM OLD.name
       OR NEW.status IS DISTINCT FROM OLD.status
       OR NEW.user_id IS DISTINCT FROM OLD.user_id THEN
        PERFORM anchor_presentation_enqueue(2::smallint, 'toolset:' || NEW.id);
        IF NEW.id IS DISTINCT FROM OLD.id THEN
            PERFORM anchor_presentation_enqueue(2::smallint, 'toolset:' || OLD.id);
        END IF;
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.anchor_presentation_on_galgame_website() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        PERFORM anchor_presentation_enqueue(2::smallint, 'website:' || NEW.id);
        RETURN NEW;
    END IF;
    IF TG_OP = 'DELETE' THEN
        PERFORM anchor_presentation_enqueue(2::smallint, 'website:' || OLD.id);
        RETURN OLD;
    END IF;
    IF NEW.id IS DISTINCT FROM OLD.id
       OR NEW.name IS DISTINCT FROM OLD.name
       OR NEW.url IS DISTINCT FROM OLD.url
       OR NEW.age_limit IS DISTINCT FROM OLD.age_limit THEN
        PERFORM anchor_presentation_enqueue(2::smallint, 'website:' || NEW.id);
        IF NEW.id IS DISTINCT FROM OLD.id THEN
            PERFORM anchor_presentation_enqueue(2::smallint, 'website:' || OLD.id);
        END IF;
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_delete(p_type text, p_sid integer) RETURNS void
    LANGUAGE sql
    AS $$
    DELETE FROM feed_activity WHERE type = p_type AND source_id = p_sid;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_rebuild_topic_likes(p_tid integer) RETURNS void
    LANGUAGE plpgsql
    AS $$
DECLARE v_scope text; v_nsfw boolean;
BEGIN
    DELETE FROM feed_activity fa USING topic_reaction x
      WHERE fa.type = 'TOPIC_LIKE' AND fa.source_id = x.id AND x.topic_id = p_tid;
    DELETE FROM feed_activity fa USING topic_reply_reaction x, topic_reply r
      WHERE fa.type = 'TOPIC_REPLY_LIKE' AND fa.source_id = x.id AND r.id = x.topic_reply_id AND r.topic_id = p_tid;
    DELETE FROM feed_activity fa USING topic_comment_like x, topic_comment c
      WHERE fa.type = 'TOPIC_COMMENT_LIKE' AND fa.source_id = x.id AND c.id = x.topic_comment_id AND c.topic_id = p_tid;
    DELETE FROM feed_activity fa USING topic_favorite x
      WHERE fa.type = 'TOPIC_FAVORITE' AND fa.source_id = x.id AND x.topic_id = p_tid;
    SELECT scope, nsfw INTO v_scope, v_nsfw FROM topic_feed_audience(p_tid);
    IF v_scope IS NULL THEN RETURN; END IF;
    PERFORM feed_upsert('TOPIC_LIKE', x.id, x.user_id, 0, '', '/topic/' || p_tid, v_nsfw, x.created, v_scope)
      FROM topic_reaction x WHERE x.topic_id = p_tid AND x.reaction = 'like';
    PERFORM feed_upsert('TOPIC_REPLY_LIKE', x.id, x.user_id, 0, '', '/topic/' || p_tid, v_nsfw, x.created, v_scope)
      FROM topic_reply_reaction x JOIN topic_reply r ON r.id = x.topic_reply_id
      WHERE r.topic_id = p_tid AND r.status = 0 AND x.reaction = 'like';
    PERFORM feed_upsert('TOPIC_COMMENT_LIKE', x.id, x.user_id, 0, '', '/topic/' || p_tid, v_nsfw, x.created, v_scope)
      FROM topic_comment_like x JOIN topic_comment c ON c.id = x.topic_comment_id
      WHERE c.topic_id = p_tid AND c.status = 0;
    PERFORM feed_upsert('TOPIC_FAVORITE', x.id, x.user_id, 0, '', '/topic/' || p_tid, v_nsfw, x.created, v_scope)
      FROM topic_favorite x WHERE x.topic_id = p_tid;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_galgame() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN PERFORM feed_delete('GALGAME_CREATION', OLD.id); RETURN OLD; END IF;
    IF NOT NEW.published THEN PERFORM feed_delete('GALGAME_CREATION', NEW.id); RETURN NEW; END IF;
    PERFORM feed_upsert('GALGAME_CREATION', NEW.id, 0, NEW.id, '', '/galgame/' || NEW.id, false, NEW.created);
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_galgame_activity() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN PERFORM feed_delete(OLD.type, OLD.id); RETURN OLD; END IF;
    IF NEW.type IN ('GALGAME_EDIT', 'GALGAME_PR_CREATION') THEN
        PERFORM feed_upsert(NEW.type, NEW.id, NEW.user_id, NEW.work_id, '', '/galgame/' || NEW.work_id, false, NEW.created);
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_galgame_like() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN PERFORM feed_delete('GALGAME_LIKE', OLD.id); RETURN OLD; END IF;
    PERFORM feed_upsert('GALGAME_LIKE', NEW.id, NEW.user_id, NEW.work_id, '', '/galgame/' || NEW.work_id, false, NEW.created);
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_galgame_quiz() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN PERFORM feed_delete('GALGAME_QUIZ_CREATION', OLD.id::integer); RETURN OLD; END IF;
    PERFORM feed_upsert('GALGAME_QUIZ_CREATION', NEW.id::integer, NEW.user_id, 0, NEW.question, '/galgame-quiz/' || NEW.id, false, NEW.created);
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_galgame_rating() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN PERFORM feed_delete('GALGAME_RATING_CREATION', OLD.id); RETURN OLD; END IF;
    IF TG_OP = 'UPDATE'
       AND (OLD.user_id, OLD.work_id, OLD.short_summary, OLD.spoiler_level, OLD.created, OLD.written_here)
           IS NOT DISTINCT FROM
           (NEW.user_id, NEW.work_id, NEW.short_summary, NEW.spoiler_level, NEW.created, NEW.written_here) THEN
        RETURN NEW;
    END IF;
    IF NOT NEW.written_here THEN
        PERFORM feed_delete('GALGAME_RATING_CREATION', NEW.id);
        RETURN NEW;
    END IF;
    PERFORM feed_upsert('GALGAME_RATING_CREATION', NEW.id, NEW.user_id, NEW.work_id,
        CASE WHEN NEW.spoiler_level <> 'none' THEN '⚠️ 该评分可能含有剧透内容，点进查看'
             ELSE SUBSTRING(COALESCE(NEW.short_summary, ''), 1, 100) END,
        '/galgame-rating/' || NEW.id, false, NEW.created);
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_galgame_rating_like() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE v_work int;
BEGIN
    IF TG_OP = 'DELETE' THEN PERFORM feed_delete('GALGAME_RATING_LIKE', OLD.id); RETURN OLD; END IF;
    SELECT work_id INTO v_work FROM galgame_rating WHERE id = NEW.galgame_rating_id;
    IF v_work IS NULL THEN
        PERFORM feed_delete('GALGAME_RATING_LIKE', NEW.id); RETURN NEW;
    END IF;
    PERFORM feed_upsert('GALGAME_RATING_LIKE', NEW.id, NEW.user_id, v_work, '', '/galgame/' || v_work, false, NEW.created);
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_galgame_resource() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        PERFORM feed_delete('GALGAME_RESOURCE_CREATION', OLD.id);
        DELETE FROM feed_activity
        WHERE type = 'GALGAME_RESOURCE_COMMENT_CREATION' AND link = '/galgame/resource/' || OLD.id;
        RETURN OLD;
    END IF;
    PERFORM feed_upsert('GALGAME_RESOURCE_CREATION', NEW.id, NEW.user_id, NEW.work_id, '', '/galgame/' || NEW.work_id, false, NEW.created);
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_galgame_resource_like() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE v_work int;
BEGIN
    IF TG_OP = 'DELETE' THEN PERFORM feed_delete('GALGAME_RESOURCE_LIKE', OLD.id); RETURN OLD; END IF;
    SELECT work_id INTO v_work FROM galgame_resource WHERE id = NEW.galgame_resource_id;
    IF v_work IS NULL THEN
        PERFORM feed_delete('GALGAME_RESOURCE_LIKE', NEW.id); RETURN NEW;
    END IF;
    PERFORM feed_upsert('GALGAME_RESOURCE_LIKE', NEW.id, NEW.user_id, v_work, '', '/galgame/' || v_work, false, NEW.created);
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_galgame_toolset() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN PERFORM feed_delete('TOOLSET_CREATION', OLD.id); RETURN OLD; END IF;
    IF NEW.status = 1 THEN PERFORM feed_delete('TOOLSET_CREATION', NEW.id); RETURN NEW; END IF;
    PERFORM feed_upsert('TOOLSET_CREATION', NEW.id, NEW.user_id, 0, NEW.name, '/toolset/' || NEW.id, false, NEW.created);
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_galgame_toolset_resource() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN PERFORM feed_delete('TOOLSET_RESOURCE_CREATION', OLD.id); RETURN OLD; END IF;
    PERFORM feed_upsert('TOOLSET_RESOURCE_CREATION', NEW.id, NEW.user_id, 0, COALESCE(NULLIF(NEW.note, ''), NEW.content), '/toolset/' || NEW.toolset_id, false, NEW.created);
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_galgame_website() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN PERFORM feed_delete('GALGAME_WEBSITE_CREATION', OLD.id); RETURN OLD; END IF;
    PERFORM feed_upsert('GALGAME_WEBSITE_CREATION', NEW.id, NEW.user_id, 0, NEW.name, '/website/' || NEW.url, (NEW.age_limit <> 'all'), NEW.created);
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_message() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE v_type text; v_tid int; v_scope text := 'public'; v_nsfw boolean;
BEGIN
    IF TG_OP = 'DELETE' THEN
        PERFORM feed_delete('MESSAGE_UPVOTE', OLD.id);
        PERFORM feed_delete('MESSAGE_SOLUTION', OLD.id);
        RETURN OLD;
    END IF;
    v_type := CASE NEW.type WHEN 'upvoted' THEN 'MESSAGE_UPVOTE' WHEN 'solution' THEN 'MESSAGE_SOLUTION' ELSE NULL END;
    IF v_type IS NOT NULL THEN
        v_tid := (regexp_match(NEW.link, '^/topic/([0-9]+)'))[1]::int;
        -- Non-topic links (v_tid NULL) keep the old unconditional path.
        IF v_tid IS NOT NULL THEN
            SELECT scope, nsfw INTO v_scope, v_nsfw FROM topic_feed_audience(v_tid);
            IF v_scope IS NULL THEN
                PERFORM feed_delete(v_type, NEW.id); RETURN NEW;
            END IF;
        END IF;
        PERFORM feed_upsert(v_type, NEW.id, NEW.sender_id, 0, NEW.content, NEW.link, COALESCE(v_nsfw, false), NEW.created, v_scope);
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_todo() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN PERFORM feed_delete('TODO_CREATION', OLD.id); RETURN OLD; END IF;
    PERFORM feed_upsert('TODO_CREATION', NEW.id, NEW.user_id, 0, NEW.content, '/update/todo', false, NEW.created);
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_topic() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE v_scope text; v_was text;
BEGIN
    IF TG_OP = 'DELETE' THEN PERFORM feed_delete('TOPIC_CREATION', OLD.id); RETURN OLD; END IF;
    v_scope := topic_feed_scope(NEW.status, NEW.access_scope);
    IF v_scope IS NOT NULL THEN
        PERFORM feed_upsert('TOPIC_CREATION', NEW.id, NEW.user_id, 0, NEW.title, '/topic/' || NEW.id, NEW.is_nsfw, NEW.created, v_scope);
    ELSE
        PERFORM feed_delete('TOPIC_CREATION', NEW.id);
    END IF;
    IF TG_OP = 'UPDATE' THEN
        v_was := topic_feed_scope(OLD.status, OLD.access_scope);
        IF v_was IS NOT NULL AND v_scope IS NULL THEN
            -- Children leave the feed with the topic. Message rows are keyed
            -- by link: exact or '?...' only — LIKE '/topic/<id>%' would also
            -- match topic 41209 when topic 4120 goes dark.
            DELETE FROM feed_activity fa USING topic_reply r
              WHERE fa.type = 'TOPIC_REPLY_CREATION' AND fa.source_id = r.id AND r.topic_id = NEW.id;
            DELETE FROM feed_activity fa USING topic_comment c
              WHERE fa.type = 'TOPIC_COMMENT_CREATION' AND fa.source_id = c.id AND c.topic_id = NEW.id;
            DELETE FROM feed_activity fa USING topic_upvote u
              WHERE fa.type = 'TOPIC_UPVOTE' AND fa.source_id = u.id AND u.topic_id = NEW.id;
            DELETE FROM feed_activity
              WHERE type IN ('MESSAGE_UPVOTE', 'MESSAGE_SOLUTION')
                AND (link = '/topic/' || NEW.id OR link LIKE '/topic/' || NEW.id || '?%');
        ELSIF v_was IS NULL AND v_scope IS NOT NULL THEN
            -- Children rejoin from the live tables.
            PERFORM feed_upsert('TOPIC_REPLY_CREATION', r.id, r.user_id, 0, COALESCE(r.content, ''), '/topic/' || NEW.id, NEW.is_nsfw, r.created, v_scope)
              FROM topic_reply r WHERE r.topic_id = NEW.id AND r.status = 0;
            PERFORM feed_upsert('TOPIC_COMMENT_CREATION', c.id, c.user_id, 0, SUBSTRING(c.content, 1, 100), '/topic/' || NEW.id, NEW.is_nsfw, c.created, v_scope)
              FROM topic_comment c WHERE c.topic_id = NEW.id AND c.status = 0;
            PERFORM feed_upsert('TOPIC_UPVOTE', u.id, u.user_id, 0, COALESCE(u.description, ''), '/topic/' || NEW.id, NEW.is_nsfw, u.created, v_scope)
              FROM topic_upvote u WHERE u.topic_id = NEW.id;
            PERFORM feed_upsert(CASE m.type WHEN 'upvoted' THEN 'MESSAGE_UPVOTE' ELSE 'MESSAGE_SOLUTION' END,
                                m.id, m.sender_id, 0, m.content, m.link, NEW.is_nsfw, m.created, v_scope)
              FROM message m
              WHERE m.type IN ('upvoted', 'solution')
                AND (m.link = '/topic/' || NEW.id OR m.link LIKE '/topic/' || NEW.id || '?%');
        ELSIF v_was IS DISTINCT FROM v_scope THEN
            UPDATE feed_activity fa SET access_scope = v_scope
              FROM topic_reply r   WHERE fa.type = 'TOPIC_REPLY_CREATION'   AND fa.source_id = r.id AND r.topic_id = NEW.id;
            UPDATE feed_activity fa SET access_scope = v_scope
              FROM topic_comment c WHERE fa.type = 'TOPIC_COMMENT_CREATION' AND fa.source_id = c.id AND c.topic_id = NEW.id;
            UPDATE feed_activity fa SET access_scope = v_scope
              FROM topic_upvote u  WHERE fa.type = 'TOPIC_UPVOTE'           AND fa.source_id = u.id AND u.topic_id = NEW.id;
            UPDATE feed_activity SET access_scope = v_scope
              WHERE type IN ('MESSAGE_UPVOTE', 'MESSAGE_SOLUTION')
                AND (link = '/topic/' || NEW.id OR link LIKE '/topic/' || NEW.id || '?%');
        END IF;
        -- A change to the topic's NSFW flag re-flags everything that hangs off it.
        IF NEW.is_nsfw IS DISTINCT FROM OLD.is_nsfw THEN
            UPDATE feed_activity fa SET is_nsfw = NEW.is_nsfw
              FROM topic_reply r   WHERE fa.type = 'TOPIC_REPLY_CREATION'   AND fa.source_id = r.id AND r.topic_id = NEW.id;
            UPDATE feed_activity fa SET is_nsfw = NEW.is_nsfw
              FROM topic_comment c WHERE fa.type = 'TOPIC_COMMENT_CREATION' AND fa.source_id = c.id AND c.topic_id = NEW.id;
            UPDATE feed_activity fa SET is_nsfw = NEW.is_nsfw
              FROM topic_upvote u  WHERE fa.type = 'TOPIC_UPVOTE'           AND fa.source_id = u.id AND u.topic_id = NEW.id;
            UPDATE feed_activity fa SET is_nsfw = NEW.is_nsfw
              WHERE fa.type IN ('MESSAGE_UPVOTE', 'MESSAGE_SOLUTION') AND fa.link = '/topic/' || NEW.id;
        END IF;
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_topic_comment() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE v_scope text; v_nsfw boolean;
BEGIN
    IF TG_OP = 'DELETE' THEN PERFORM feed_delete('TOPIC_COMMENT_CREATION', OLD.id); RETURN OLD; END IF;
    SELECT scope, nsfw INTO v_scope, v_nsfw FROM topic_feed_audience(NEW.topic_id);
    IF NEW.status <> 0 OR v_scope IS NULL THEN
        PERFORM feed_delete('TOPIC_COMMENT_CREATION', NEW.id); RETURN NEW;
    END IF;
    PERFORM feed_upsert('TOPIC_COMMENT_CREATION', NEW.id, NEW.user_id, 0, SUBSTRING(NEW.content, 1, 100), '/topic/' || NEW.topic_id, v_nsfw, NEW.created, v_scope);
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_topic_comment_like() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE v_tid int; v_status int; v_scope text; v_nsfw boolean;
BEGIN
    IF TG_OP = 'DELETE' THEN PERFORM feed_delete('TOPIC_COMMENT_LIKE', OLD.id); RETURN OLD; END IF;
    SELECT topic_id, status INTO v_tid, v_status FROM topic_comment WHERE id = NEW.topic_comment_id;
    SELECT scope, nsfw INTO v_scope, v_nsfw FROM topic_feed_audience(v_tid);
    IF v_status IS DISTINCT FROM 0 OR v_scope IS NULL THEN
        PERFORM feed_delete('TOPIC_COMMENT_LIKE', NEW.id); RETURN NEW;
    END IF;
    PERFORM feed_upsert('TOPIC_COMMENT_LIKE', NEW.id, NEW.user_id, 0, '', '/topic/' || v_tid, v_nsfw, NEW.created, v_scope);
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_topic_comment_likes() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE v_scope text; v_nsfw boolean;
BEGIN
    DELETE FROM feed_activity fa USING topic_comment_like x
      WHERE fa.type = 'TOPIC_COMMENT_LIKE' AND fa.source_id = x.id AND x.topic_comment_id = NEW.id;
    SELECT scope, nsfw INTO v_scope, v_nsfw FROM topic_feed_audience(NEW.topic_id);
    IF NEW.status <> 0 OR v_scope IS NULL THEN RETURN NEW; END IF;
    PERFORM feed_upsert('TOPIC_COMMENT_LIKE', x.id, x.user_id, 0, '', '/topic/' || NEW.topic_id, v_nsfw, x.created, v_scope)
      FROM topic_comment_like x WHERE x.topic_comment_id = NEW.id;
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_topic_favorite() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE v_scope text; v_nsfw boolean;
BEGIN
    IF TG_OP = 'DELETE' THEN PERFORM feed_delete('TOPIC_FAVORITE', OLD.id); RETURN OLD; END IF;
    SELECT scope, nsfw INTO v_scope, v_nsfw FROM topic_feed_audience(NEW.topic_id);
    IF v_scope IS NULL THEN
        PERFORM feed_delete('TOPIC_FAVORITE', NEW.id); RETURN NEW;
    END IF;
    PERFORM feed_upsert('TOPIC_FAVORITE', NEW.id, NEW.user_id, 0, '', '/topic/' || NEW.topic_id, v_nsfw, NEW.created, v_scope);
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_topic_likes() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    PERFORM feed_rebuild_topic_likes(NEW.id);
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_topic_reaction() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE v_scope text; v_nsfw boolean;
BEGIN
    IF TG_OP = 'DELETE' THEN PERFORM feed_delete('TOPIC_LIKE', OLD.id); RETURN OLD; END IF;
    SELECT scope, nsfw INTO v_scope, v_nsfw FROM topic_feed_audience(NEW.topic_id);
    IF NEW.reaction <> 'like' OR v_scope IS NULL THEN
        PERFORM feed_delete('TOPIC_LIKE', NEW.id); RETURN NEW;
    END IF;
    PERFORM feed_upsert('TOPIC_LIKE', NEW.id, NEW.user_id, 0, '', '/topic/' || NEW.topic_id, v_nsfw, NEW.created, v_scope);
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_topic_reply() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE v_scope text; v_nsfw boolean;
BEGIN
    IF TG_OP = 'DELETE' THEN PERFORM feed_delete('TOPIC_REPLY_CREATION', OLD.id); RETURN OLD; END IF;
    SELECT scope, nsfw INTO v_scope, v_nsfw FROM topic_feed_audience(NEW.topic_id);
    IF NEW.status <> 0 OR v_scope IS NULL THEN
        PERFORM feed_delete('TOPIC_REPLY_CREATION', NEW.id); RETURN NEW;
    END IF;
    PERFORM feed_upsert('TOPIC_REPLY_CREATION', NEW.id, NEW.user_id, 0, COALESCE(NEW.content, ''), '/topic/' || NEW.topic_id, v_nsfw, NEW.created, v_scope);
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_topic_reply_likes() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE v_scope text; v_nsfw boolean;
BEGIN
    DELETE FROM feed_activity fa USING topic_reply_reaction x
      WHERE fa.type = 'TOPIC_REPLY_LIKE' AND fa.source_id = x.id AND x.topic_reply_id = NEW.id;
    SELECT scope, nsfw INTO v_scope, v_nsfw FROM topic_feed_audience(NEW.topic_id);
    IF NEW.status <> 0 OR v_scope IS NULL THEN RETURN NEW; END IF;
    PERFORM feed_upsert('TOPIC_REPLY_LIKE', x.id, x.user_id, 0, '', '/topic/' || NEW.topic_id, v_nsfw, x.created, v_scope)
      FROM topic_reply_reaction x WHERE x.topic_reply_id = NEW.id AND x.reaction = 'like';
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_topic_reply_reaction() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE v_tid int; v_status int; v_scope text; v_nsfw boolean;
BEGIN
    IF TG_OP = 'DELETE' THEN PERFORM feed_delete('TOPIC_REPLY_LIKE', OLD.id); RETURN OLD; END IF;
    SELECT topic_id, status INTO v_tid, v_status FROM topic_reply WHERE id = NEW.topic_reply_id;
    SELECT scope, nsfw INTO v_scope, v_nsfw FROM topic_feed_audience(v_tid);
    IF NEW.reaction <> 'like' OR v_status IS DISTINCT FROM 0 OR v_scope IS NULL THEN
        PERFORM feed_delete('TOPIC_REPLY_LIKE', NEW.id); RETURN NEW;
    END IF;
    PERFORM feed_upsert('TOPIC_REPLY_LIKE', NEW.id, NEW.user_id, 0, '', '/topic/' || v_tid, v_nsfw, NEW.created, v_scope);
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_topic_upvote() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE v_scope text; v_nsfw boolean;
BEGIN
    IF TG_OP = 'DELETE' THEN PERFORM feed_delete('TOPIC_UPVOTE', OLD.id); RETURN OLD; END IF;
    SELECT scope, nsfw INTO v_scope, v_nsfw FROM topic_feed_audience(NEW.topic_id);
    IF v_scope IS NULL THEN
        PERFORM feed_delete('TOPIC_UPVOTE', NEW.id); RETURN NEW;
    END IF;
    PERFORM feed_upsert('TOPIC_UPVOTE', NEW.id, NEW.user_id, 0, COALESCE(NEW.description, ''), '/topic/' || NEW.topic_id, v_nsfw, NEW.created, v_scope);
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_sync_update_log() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN PERFORM feed_delete('UPDATE_LOG_CREATION', OLD.id); RETURN OLD; END IF;
    PERFORM feed_upsert('UPDATE_LOG_CREATION', NEW.id, NEW.user_id, 0, NEW.content, '/update/history', false, NEW.created);
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.feed_upsert(p_type text, p_sid integer, p_uid integer, p_work_id integer, p_content text, p_link text, p_nsfw boolean, p_created timestamp with time zone, p_scope text DEFAULT 'public'::text) RETURNS void
    LANGUAGE sql
    AS $$
    INSERT INTO feed_activity (type, source_id, user_id, work_id, content, link, is_nsfw, created, access_scope)
    VALUES (p_type, p_sid, p_uid, p_work_id, p_content, p_link, p_nsfw, p_created, p_scope)
    ON CONFLICT (type, source_id) DO UPDATE SET
        user_id = EXCLUDED.user_id, work_id = EXCLUDED.work_id,
        content = EXCLUDED.content, link = EXCLUDED.link,
        is_nsfw = EXCLUDED.is_nsfw, created = EXCLUDED.created,
        access_scope = EXCLUDED.access_scope;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.message_backfill_refs() RETURNS bigint
    LANGUAGE plpgsql
    AS $_$
DECLARE
    placed bigint := 0;
    n      bigint;
    comment_family constant text[] := ARRAY['commented', 'replied', 'mentioned', 'followed', 'liked'];
BEGIN
    UPDATE message m SET subject_kind = 'lottery', subject_id = c.pick, root_kind = 'topic', root_id = c.topic_id
    FROM (
        SELECT x.id, x.topic_id, COALESCE(
            (SELECT min(l.id) FROM topic_lottery l WHERE l.topic_id = x.topic_id HAVING count(*) = 1),
            (SELECT min(l.id) FROM topic_lottery l
                JOIN topic_lottery_entry e ON e.lottery_id = l.id AND e.user_id = x.receiver_id
                WHERE l.topic_id = x.topic_id HAVING count(*) = 1)) AS pick
        FROM (SELECT id, receiver_id, (regexp_match(link, '^/topic/([0-9]{1,18})(?:[?&#/]|$)'))[1]::bigint AS topic_id
              FROM message
              WHERE subject_kind IS NULL AND type IN ('lottery-won', 'lottery-closed', 'lottery-expired')) x
        WHERE x.topic_id IS NOT NULL
    ) c
    WHERE m.id = c.id AND c.pick IS NOT NULL;
    GET DIAGNOSTICS n = ROW_COUNT;
    placed := placed + n;

    UPDATE message m SET subject_kind = 'poll', subject_id = c.pick, root_kind = 'topic', root_id = c.topic_id
    FROM (
        SELECT x.id, x.topic_id, COALESCE(
            (SELECT min(p.id) FROM topic_poll p WHERE p.topic_id = x.topic_id HAVING count(*) = 1),
            (SELECT min(p.id) FROM topic_poll p
                WHERE p.topic_id = x.topic_id
                  AND EXISTS (SELECT 1 FROM topic_poll_vote v WHERE v.poll_id = p.id AND v.user_id = x.receiver_id)
                HAVING count(*) = 1)) AS pick
        FROM (SELECT id, receiver_id, (regexp_match(link, '^/topic/([0-9]{1,18})(?:[?&#/]|$)'))[1]::bigint AS topic_id
              FROM message
              WHERE subject_kind IS NULL AND type = 'poll-closed') x
        WHERE x.topic_id IS NOT NULL
    ) c
    WHERE m.id = c.id AND c.pick IS NOT NULL;
    GET DIAGNOSTICS n = ROW_COUNT;
    placed := placed + n;

    -- A fold moves created to its newest reply and sender_id to that reply's
    -- author, but never rewrites the link (the fold's first floor).
    UPDATE message m SET subject_kind = 'reply', subject_id = c.pick, root_kind = 'topic', root_id = c.topic_id
    FROM (
        SELECT x.id, x.topic_id,
            (SELECT r.id FROM topic_reply r
             WHERE r.topic_id = x.topic_id AND r.user_id = x.sender_id AND r.floor >= x.floor
               AND r.created <= x.created + interval '1 minute'
             ORDER BY r.floor DESC LIMIT 1) AS pick
        FROM (SELECT id, sender_id, created, t[1]::bigint AS topic_id, t[2]::int AS floor
              FROM (SELECT id, sender_id, created, regexp_match(link, '^/topic/([0-9]{1,18})\?reply=([0-9]{1,9})(?:[&#]|$)') AS t
                    FROM message WHERE subject_kind IS NULL AND type = 'subscribed-topic') s
              WHERE t IS NOT NULL) x
    ) c
    WHERE m.id = c.id AND c.pick IS NOT NULL;
    GET DIAGNOSTICS n = ROW_COUNT;
    placed := placed + n;

    UPDATE message m SET subject_kind = 'reply', subject_id = r.id, root_kind = 'topic', root_id = x.topic_id
    FROM (SELECT id, t[1]::bigint AS topic_id, t[2]::int AS floor
          FROM (SELECT id, regexp_match(link, '^/topic/([0-9]{1,18})\?reply=([0-9]{1,9})(?:[&#]|$)') AS t
                FROM message WHERE subject_kind IS NULL) s
          WHERE t IS NOT NULL) x
    JOIN topic_reply r ON r.topic_id = x.topic_id AND r.floor = x.floor
    WHERE m.id = x.id;
    GET DIAGNOSTICS n = ROW_COUNT;
    placed := placed + n;

    UPDATE message m SET subject_kind = 'topic_comment', subject_id = x.t[2]::bigint, root_kind = 'topic', root_id = x.t[1]::bigint
    FROM (SELECT id, regexp_match(link, '^/topic/([0-9]{1,18})\?comment=([0-9]{1,18})(?:[&#]|$)') AS t
          FROM message WHERE subject_kind IS NULL) x
    WHERE m.id = x.id AND x.t IS NOT NULL;
    GET DIAGNOSTICS n = ROW_COUNT;
    placed := placed + n;

    UPDATE message m SET subject_kind = 'topic', subject_id = x.topic_id, root_kind = 'topic', root_id = x.topic_id
    FROM (SELECT id, (regexp_match(link, '^/topic/([0-9]{1,18})(?:[?&#/]|$)'))[1]::bigint AS topic_id
          FROM message WHERE subject_kind IS NULL) x
    WHERE m.id = x.id AND x.topic_id IS NOT NULL;
    GET DIAGNOSTICS n = ROW_COUNT;
    placed := placed + n;

    UPDATE message m SET subject_kind = 'community_post', subject_id = x.t[2]::bigint, root_kind = 'work', root_id = x.t[1]::bigint
    FROM (SELECT id, regexp_match(link, '^/galgame/([0-9]{1,18})\?comment=([0-9]{1,18})(?:[&#]|$)') AS t
          FROM message WHERE subject_kind IS NULL) x
    WHERE m.id = x.id AND x.t IS NOT NULL;
    GET DIAGNOSTICS n = ROW_COUNT;
    placed := placed + n;

    UPDATE message m SET subject_kind = c.kind, subject_id = c.pick, root_kind = 'work', root_id = c.work_id
    FROM (
        SELECT x.id, x.work_id, min(k.kind) AS kind, min(k.pick) AS pick
        FROM (SELECT id, sender_id, receiver_id, (regexp_match(link, '^/galgame/([0-9]{1,18})(?:[?&#/]|$)'))[1]::bigint AS work_id
              FROM message WHERE subject_kind IS NULL AND type = 'liked') x
        JOIN LATERAL (
            SELECT 'work' AS kind, g.id::bigint AS pick FROM galgame g
            WHERE g.id = x.work_id AND g.creator_user_id = x.receiver_id
              AND EXISTS (SELECT 1 FROM galgame_like l WHERE l.work_id = g.id AND l.user_id = x.sender_id)
            UNION ALL
            SELECT 'resource', r.id FROM galgame_resource r
            WHERE r.work_id = x.work_id AND r.user_id = x.receiver_id
              AND EXISTS (SELECT 1 FROM galgame_resource_like l WHERE l.galgame_resource_id = r.id AND l.user_id = x.sender_id)
            UNION ALL
            SELECT 'rating', g.id FROM galgame_rating g
            WHERE g.work_id = x.work_id AND g.user_id = x.receiver_id
              AND EXISTS (SELECT 1 FROM galgame_rating_like l WHERE l.galgame_rating_id = g.id AND l.user_id = x.sender_id)
        ) k ON true
        WHERE x.work_id IS NOT NULL
        GROUP BY x.id, x.work_id
        HAVING count(*) = 1
    ) c
    WHERE m.id = c.id;
    GET DIAGNOSTICS n = ROW_COUNT;
    placed := placed + n;

    UPDATE message m SET subject_kind = 'resource', subject_id = c.pick, root_kind = 'work', root_id = c.work_id
    FROM (
        SELECT x.id, x.work_id, COALESCE(
            (SELECT min(r.id) FROM galgame_resource r
             WHERE r.work_id = x.work_id AND r.user_id = x.receiver_id HAVING count(*) = 1),
            (SELECT min(r.id) FROM galgame_resource r
             WHERE r.work_id = x.work_id AND r.user_id = x.receiver_id AND r.status = 1 HAVING count(*) = 1)) AS pick
        FROM (SELECT id, receiver_id, (regexp_match(link, '^/galgame/([0-9]{1,18})(?:[?&#/]|$)'))[1]::bigint AS work_id
              FROM message WHERE subject_kind IS NULL AND type = 'expired') x
        WHERE x.work_id IS NOT NULL
    ) c
    WHERE m.id = c.id AND c.pick IS NOT NULL;
    GET DIAGNOSTICS n = ROW_COUNT;
    placed := placed + n;

    UPDATE message m SET subject_kind = 'work', subject_id = x.work_id, root_kind = 'work', root_id = x.work_id
    FROM (SELECT id, (regexp_match(link, '^/galgame/([0-9]{1,18})(?:[?&#/]|$)'))[1]::bigint AS work_id
          FROM message WHERE subject_kind IS NULL) x
    WHERE m.id = x.id AND x.work_id IS NOT NULL;
    GET DIAGNOSTICS n = ROW_COUNT;
    placed := placed + n;

    UPDATE message m SET subject_kind = 'resource', subject_id = x.resource_id,
        root_kind = CASE WHEN x.wall THEN 'resource' WHEN w.work_id IS NOT NULL THEN 'work' END,
        root_id = CASE WHEN x.wall THEN x.resource_id ELSE w.work_id END
    FROM (SELECT id, type = ANY (comment_family) AS wall,
                 (regexp_match(link, '^/galgame/resource/([0-9]{1,18})(?:[?&#/]|$)'))[1]::bigint AS resource_id
          FROM message WHERE subject_kind IS NULL) x
    LEFT JOIN LATERAL (
        SELECT COALESCE(
            (SELECT r.work_id FROM galgame_resource r WHERE r.id = x.resource_id),
            (SELECT g.work_id FROM galgame_resource_relocation g WHERE g.resource_id = x.resource_id))::bigint AS work_id
    ) w ON true
    WHERE m.id = x.id AND x.resource_id IS NOT NULL;
    GET DIAGNOSTICS n = ROW_COUNT;
    placed := placed + n;

    UPDATE message m SET subject_kind = 'rating', subject_id = x.rating_id,
        root_kind = CASE WHEN x.wall THEN 'rating' WHEN g.work_id IS NOT NULL THEN 'work' END,
        root_id = CASE WHEN x.wall THEN x.rating_id ELSE g.work_id END
    FROM (SELECT id, type = ANY (comment_family) AS wall,
                 (regexp_match(link, '^/galgame-rating/([0-9]{1,18})(?:[?&#/]|$)'))[1]::bigint AS rating_id
          FROM message WHERE subject_kind IS NULL) x
    LEFT JOIN galgame_rating g ON g.id = x.rating_id
    WHERE m.id = x.id AND x.rating_id IS NOT NULL;
    GET DIAGNOSTICS n = ROW_COUNT;
    placed := placed + n;

    UPDATE message m SET subject_kind = 'quiz_answer', subject_id = a.id, root_kind = 'quiz', root_id = x.quiz_id
    FROM (SELECT id, sender_id, (regexp_match(link, '^/galgame-quiz/([0-9]{1,18})(?:[?&#/]|$)'))[1]::bigint AS quiz_id
          FROM message WHERE subject_kind IS NULL AND type = 'quiz-answered') x
    JOIN galgame_quiz_answer a ON a.quiz_id = x.quiz_id AND a.user_id = x.sender_id
    WHERE m.id = x.id;
    GET DIAGNOSTICS n = ROW_COUNT;
    placed := placed + n;

    UPDATE message m SET subject_kind = 'quiz', subject_id = x.quiz_id, root_kind = 'quiz', root_id = x.quiz_id
    FROM (SELECT id, (regexp_match(link, '^/galgame-quiz/([0-9]{1,18})(?:[?&#/]|$)'))[1]::bigint AS quiz_id
          FROM message WHERE subject_kind IS NULL) x
    WHERE m.id = x.id AND x.quiz_id IS NOT NULL;
    GET DIAGNOSTICS n = ROW_COUNT;
    placed := placed + n;

    UPDATE message m SET subject_kind = 'toolset', subject_id = x.toolset_id, root_kind = 'toolset', root_id = x.toolset_id
    FROM (SELECT id, (regexp_match(link, '^/toolset/([0-9]{1,18})(?:[?&#/]|$)'))[1]::bigint AS toolset_id
          FROM message WHERE subject_kind IS NULL) x
    WHERE m.id = x.id AND x.toolset_id IS NOT NULL;
    GET DIAGNOSTICS n = ROW_COUNT;
    placed := placed + n;

    UPDATE message m SET subject_kind = 'website', subject_id = w.id, root_kind = 'website', root_id = w.id
    FROM (SELECT id, (regexp_match(link, '^/website/([^?#/]+)'))[1] AS host
          FROM message WHERE subject_kind IS NULL) x
    JOIN galgame_website w ON w.url = x.host
    WHERE m.id = x.id;
    GET DIAGNOSTICS n = ROW_COUNT;
    placed := placed + n;

    UPDATE message m SET subject_kind = 'user', subject_id = x.user_id, root_kind = 'user', root_id = x.user_id
    FROM (SELECT id, (regexp_match(link, '^/user/([0-9]{1,18})(?:[?&#/]|$)'))[1]::bigint AS user_id
          FROM message WHERE subject_kind IS NULL) x
    WHERE m.id = x.id AND x.user_id IS NOT NULL;
    GET DIAGNOSTICS n = ROW_COUNT;
    placed := placed + n;

    RETURN placed;
END $_$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.topic_feed_audience(p_tid integer, OUT scope text, OUT nsfw boolean) RETURNS record
    LANGUAGE sql STABLE
    AS $$
    SELECT topic_feed_scope(status, access_scope), is_nsfw FROM topic WHERE id = p_tid;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.topic_feed_scope(p_status integer, p_scope text) RETURNS text
    LANGUAGE sql IMMUTABLE
    AS $$
    SELECT CASE WHEN p_status = 0 AND p_scope IN ('public', 'login') THEN p_scope END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.user_purge_archive_attach() RETURNS integer
    LANGUAGE plpgsql
    AS $$
DECLARE
    t record;
    n integer := 0;
BEGIN
    FOR t IN
        SELECT c.relname
          FROM pg_class c
         WHERE c.relnamespace = 'public'::regnamespace
           AND c.relkind = 'r'
           AND NOT c.relispartition
           AND c.relname NOT IN ('user_purge_archive', '_migrations')
           AND NOT EXISTS (SELECT 1 FROM pg_trigger g
                            WHERE g.tgrelid = c.oid AND g.tgname = 'trg_user_purge_archive')
         ORDER BY c.relname
    LOOP
        EXECUTE format(
            'CREATE OR REPLACE TRIGGER trg_user_purge_archive
                 AFTER INSERT OR UPDATE OR DELETE ON public.%I
                 FOR EACH ROW
                 WHEN (coalesce(current_setting(''kungal.purge_id'', true), '''') <> '''')
                 EXECUTE FUNCTION user_purge_capture()', t.relname);
        n := n + 1;
    END LOOP;
    RETURN n;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.user_purge_capture() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
    v_row     jsonb;
    v_changed jsonb;
    v_pk      jsonb;
BEGIN
    IF TG_OP = 'INSERT' THEN
        v_row := to_jsonb(NEW);
    ELSE
        v_row := to_jsonb(OLD);
    END IF;
    IF TG_OP = 'UPDATE' THEN
        SELECT jsonb_object_agg(n.key, n.value) INTO v_changed
          FROM jsonb_each(to_jsonb(NEW)) n
         WHERE n.value IS DISTINCT FROM v_row -> n.key;
        IF v_changed IS NULL THEN
            RETURN NULL;
        END IF;
    END IF;
    SELECT jsonb_object_agg(a.attname, v_row -> a.attname) INTO v_pk
      FROM pg_index i
      JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY (i.indkey)
     WHERE i.indrelid = TG_RELID AND i.indisprimary;
    INSERT INTO public.user_purge_archive
        (purge_id, target_user_id, operator_id, table_name, operation, row_pk, row_data, new_values)
    VALUES (current_setting('kungal.purge_id')::uuid,
            current_setting('kungal.purge_target_user_id')::integer,
            current_setting('kungal.purge_operator_id')::integer,
            TG_TABLE_NAME, lower(TG_OP), v_pk, v_row, v_changed);
    RETURN NULL;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.user_purge_restore(p_purge_id uuid) RETURNS TABLE(table_name text, operation text, archived bigint, restored bigint)
    LANGUAGE plpgsql
    AS $_$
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
END $_$;
-- +goose StatementEnd

CREATE TABLE public.activity_push_queue (
    type character varying(64) NOT NULL,
    source_id integer NOT NULL,
    backfill boolean DEFAULT false NOT NULL,
    enqueued timestamp with time zone DEFAULT clock_timestamp() NOT NULL
);

CREATE TABLE public.activity_push_sent (
    type character varying(64) NOT NULL,
    source_id integer NOT NULL,
    actor_id integer NOT NULL,
    revision bigint NOT NULL,
    removed boolean NOT NULL,
    sent_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE public.anchor_presentation_queue (
    anchor_kind smallint NOT NULL,
    anchor_id character varying(128) NOT NULL,
    enqueued timestamp with time zone DEFAULT clock_timestamp() NOT NULL
);

CREATE TABLE public.anchor_presentation_sent (
    anchor_kind smallint NOT NULL,
    anchor_id character varying(128) NOT NULL,
    revision bigint NOT NULL,
    removed boolean NOT NULL,
    sent_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE public.annual_recap (
    user_id integer NOT NULL,
    year smallint NOT NULL,
    data jsonb NOT NULL,
    galgame_index integer DEFAULT 0 NOT NULL,
    viewed_at timestamp with time zone,
    draw_points integer,
    drawn_at timestamp with time zone,
    feedback text,
    feedback_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    is_public boolean DEFAULT false NOT NULL
);

CREATE TABLE public.annual_recap_site (
    year smallint NOT NULL,
    data jsonb NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE public.chat_message (
    id integer NOT NULL,
    chatroom_name text NOT NULL,
    content character varying(1000) NOT NULL,
    is_recall boolean DEFAULT false NOT NULL,
    recall_time timestamp(3) with time zone,
    chat_room_id integer NOT NULL,
    sender_id integer NOT NULL,
    receiver_id integer,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL
);

CREATE SEQUENCE public.chat_message_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.chat_message_id_seq OWNED BY public.chat_message.id;

CREATE TABLE public.chat_message_read_by (
    id integer NOT NULL,
    read_time timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    chat_message_id integer NOT NULL,
    user_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL
);

CREATE SEQUENCE public.chat_message_read_by_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.chat_message_read_by_id_seq OWNED BY public.chat_message_read_by.id;

CREATE TABLE public.chat_room (
    id integer NOT NULL,
    name text DEFAULT ''::text NOT NULL,
    avatar text DEFAULT ''::text NOT NULL,
    type text NOT NULL,
    last_message_content text DEFAULT ''::text NOT NULL,
    last_message_time timestamp(3) with time zone,
    last_message_sender_id integer,
    last_message_sender_name text DEFAULT ''::text NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL
);

CREATE SEQUENCE public.chat_room_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.chat_room_id_seq OWNED BY public.chat_room.id;

CREATE TABLE public.chat_room_participant (
    id integer NOT NULL,
    chat_room_id integer NOT NULL,
    user_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL
);

CREATE SEQUENCE public.chat_room_participant_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.chat_room_participant_id_seq OWNED BY public.chat_room_participant.id;

CREATE TABLE public.config_secret (
    key text NOT NULL,
    cipher bytea NOT NULL,
    updated_by integer,
    updated timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT config_secret_key_check CHECK ((key ~ '^[A-Z][A-Z0-9_]*$'::text))
);

CREATE TABLE public.config_secret_audit (
    id bigint NOT NULL,
    key text NOT NULL,
    action text NOT NULL,
    old_shown text DEFAULT ''::text NOT NULL,
    new_shown text DEFAULT ''::text NOT NULL,
    note text DEFAULT ''::text NOT NULL,
    user_id integer,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT config_secret_audit_action_check CHECK ((action = ANY (ARRAY['set'::text, 'delete'::text, 'import'::text])))
);

CREATE SEQUENCE public.config_secret_audit_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.config_secret_audit_id_seq OWNED BY public.config_secret_audit.id;

CREATE TABLE public.dlsite_store_link (
    product_id character varying(10) NOT NULL,
    short_url text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);

COMMENT ON TABLE public.dlsite_store_link IS 'Cache of infra /v2/store purchase short links (080). One row per DLsite workno; infra owns the alias, this is a copy so the render path never calls out.';

CREATE TABLE public.doc_article (
    id integer NOT NULL,
    title character varying(233) NOT NULL,
    slug character varying(233) NOT NULL,
    path character varying(255) NOT NULL,
    description character varying(777) NOT NULL,
    banner character varying(777) DEFAULT ''::character varying NOT NULL,
    status integer DEFAULT 1 NOT NULL,
    is_pin boolean DEFAULT false NOT NULL,
    view integer DEFAULT 0 NOT NULL,
    published_time timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    edited_time timestamp(3) with time zone,
    content_markdown character varying(100007) NOT NULL,
    category_id integer NOT NULL,
    author_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    banner_image_hash character varying(128) DEFAULT ''::character varying NOT NULL
);

CREATE SEQUENCE public.doc_article_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.doc_article_id_seq OWNED BY public.doc_article.id;

CREATE TABLE public.doc_category (
    id integer NOT NULL,
    slug character varying(128) NOT NULL,
    title character varying(233) NOT NULL,
    description character varying(777) DEFAULT ''::character varying NOT NULL,
    icon character varying(128) DEFAULT ''::character varying NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL
);

CREATE SEQUENCE public.doc_category_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.doc_category_id_seq OWNED BY public.doc_category.id;

CREATE TABLE public.feed_activity (
    id bigint NOT NULL,
    type character varying(64) NOT NULL,
    source_id integer NOT NULL,
    user_id integer DEFAULT 0 NOT NULL,
    work_id integer DEFAULT 0 CONSTRAINT feed_activity_galgame_id_not_null NOT NULL,
    content text DEFAULT ''::text NOT NULL,
    link text DEFAULT ''::text NOT NULL,
    is_nsfw boolean DEFAULT false NOT NULL,
    created timestamp with time zone NOT NULL,
    access_scope text DEFAULT 'public'::text NOT NULL
);

CREATE SEQUENCE public.feed_activity_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.feed_activity_id_seq OWNED BY public.feed_activity.id;

CREATE TABLE public.friend_link (
    id integer NOT NULL,
    category text NOT NULL,
    name text NOT NULL,
    link text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    banner text DEFAULT ''::text NOT NULL,
    status text DEFAULT 'normal'::text NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    created timestamp with time zone DEFAULT now() NOT NULL,
    updated timestamp with time zone DEFAULT now() NOT NULL,
    banner_image_hash character varying(128) DEFAULT ''::character varying NOT NULL
);

CREATE SEQUENCE public.friend_link_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.friend_link_id_seq OWNED BY public.friend_link.id;

CREATE TABLE public.galgame (
    id integer NOT NULL,
    view integer DEFAULT 0 NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL,
    like_count integer DEFAULT 0 NOT NULL,
    favorite_count integer DEFAULT 0 NOT NULL,
    resource_count integer DEFAULT 0 NOT NULL,
    comment_count integer DEFAULT 0 NOT NULL,
    contributor_count integer DEFAULT 0 NOT NULL,
    rating_count integer DEFAULT 0 NOT NULL,
    release_date date,
    resource_update_time timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    view_7d integer DEFAULT 0 NOT NULL,
    view_30d integer DEFAULT 0 NOT NULL,
    resource_publish_banned boolean DEFAULT false NOT NULL,
    creator_user_id integer,
    published boolean DEFAULT false NOT NULL,
    content_limit text,
    release_date_synced_at timestamp with time zone,
    catalog_checked_at timestamp with time zone,
    catalog_rendered boolean DEFAULT true NOT NULL,
    original_language text,
    resource_publish_ban_reason text
);

COMMENT ON COLUMN public.galgame.creator_user_id IS 'Frozen wiki-era submitter (A2-3). Backfilled once from /internal/galgame/meta; NULL = unknown.';

COMMENT ON COLUMN public.galgame.published IS 'Sticky SEO/index flag (078). True after the first galgame_resource on this row; not cleared when resources are deleted. Independent of catalog claim_state.';

COMMENT ON COLUMN public.galgame.content_limit IS 'Cache of catalog''s display verdict (079). NULL = not synced yet, and not filtered. Written only by the content-limit sync; catalog owns the value.';

COMMENT ON COLUMN public.galgame.release_date_synced_at IS 'When the catalog mirror last wrote this row''s release_date (092). NULL = catalog has never confirmed it, which is what the fill lane looks for. Not user-visible.';

CREATE TABLE public.galgame_activity (
    id integer NOT NULL,
    wiki_revision_id bigint,
    work_id integer CONSTRAINT galgame_activity_galgame_id_not_null NOT NULL,
    user_id integer NOT NULL,
    type text DEFAULT 'GALGAME_EDIT'::text NOT NULL,
    created timestamp with time zone DEFAULT now() NOT NULL,
    wiki_revision_number integer,
    edit_revision_id bigint,
    edit_changed_fields jsonb
);

CREATE SEQUENCE public.galgame_activity_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_activity_id_seq OWNED BY public.galgame_activity.id;

CREATE TABLE public.galgame_collection (
    id bigint NOT NULL,
    user_id integer NOT NULL,
    name character varying(60) NOT NULL,
    description character varying(500) DEFAULT ''::character varying NOT NULL,
    visibility character varying(16) DEFAULT 'public'::character varying NOT NULL,
    is_default boolean DEFAULT false NOT NULL,
    item_count integer DEFAULT 0 NOT NULL,
    created timestamp with time zone DEFAULT now() NOT NULL,
    updated timestamp with time zone DEFAULT now() NOT NULL,
    catalog_folder_id bigint,
    CONSTRAINT galgame_collection_visibility_check CHECK (((visibility)::text = ANY ((ARRAY['public'::character varying, 'private'::character varying, 'restricted'::character varying])::text[])))
);

COMMENT ON COLUMN public.galgame_collection.visibility IS 'public = anyone; private = owner only; restricted = owner + galgame_collection_viewer rows.';

CREATE SEQUENCE public.galgame_collection_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_collection_id_seq OWNED BY public.galgame_collection.id;

CREATE TABLE public.galgame_collection_view (
    catalog_folder_id bigint NOT NULL,
    view_count bigint DEFAULT 0 NOT NULL,
    updated timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE public.galgame_comment_community_map (
    old_comment_id integer NOT NULL,
    thread_id bigint NOT NULL,
    post_id bigint NOT NULL,
    work_id integer CONSTRAINT galgame_comment_community_map_galgame_id_not_null NOT NULL
);

CREATE TABLE public.galgame_contributor (
    id bigint NOT NULL,
    work_id bigint CONSTRAINT galgame_contributor_galgame_id_not_null NOT NULL,
    user_id bigint NOT NULL,
    first_at timestamp with time zone NOT NULL,
    last_at timestamp with time zone NOT NULL,
    revision_count integer DEFAULT 0 NOT NULL,
    source smallint DEFAULT 0 NOT NULL
);

COMMENT ON COLUMN public.galgame_contributor.source IS '0 = wiki-era seed (cmd/seed-contributors), 1 = catalog revision sync. Never rewritten on conflict.';

CREATE SEQUENCE public.galgame_contributor_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_contributor_id_seq OWNED BY public.galgame_contributor.id;

CREATE TABLE public.galgame_like (
    id integer NOT NULL,
    work_id integer CONSTRAINT galgame_like_galgame_id_not_null NOT NULL,
    user_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL
);

CREATE SEQUENCE public.galgame_like_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_like_id_seq OWNED BY public.galgame_like.id;

CREATE TABLE public.galgame_merge_discarded (
    id bigint NOT NULL,
    old_work_id integer CONSTRAINT galgame_merge_discarded_old_gid_not_null NOT NULL,
    new_work_id integer CONSTRAINT galgame_merge_discarded_new_gid_not_null NOT NULL,
    table_name text NOT NULL,
    "row" jsonb NOT NULL,
    created timestamp with time zone DEFAULT now() NOT NULL
);

CREATE SEQUENCE public.galgame_merge_discarded_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_merge_discarded_id_seq OWNED BY public.galgame_merge_discarded.id;

CREATE TABLE public.galgame_merge_fold (
    id bigint NOT NULL,
    old_work_id integer NOT NULL,
    new_work_id integer NOT NULL,
    folded_at timestamp with time zone DEFAULT now() NOT NULL,
    old_row jsonb,
    survivor_before jsonb,
    survivor_after jsonb,
    undone_at timestamp with time zone,
    undo_problems jsonb
);

CREATE SEQUENCE public.galgame_merge_fold_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_merge_fold_id_seq OWNED BY public.galgame_merge_fold.id;

CREATE TABLE public.galgame_merge_fold_row (
    id bigint NOT NULL,
    fold_id bigint NOT NULL,
    table_name text NOT NULL,
    action text NOT NULL,
    row_key jsonb NOT NULL,
    before jsonb
);

CREATE SEQUENCE public.galgame_merge_fold_row_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_merge_fold_row_id_seq OWNED BY public.galgame_merge_fold_row.id;

CREATE TABLE public.galgame_post_like (
    id bigint NOT NULL,
    post_id bigint NOT NULL,
    user_id integer NOT NULL,
    created timestamp with time zone DEFAULT now() NOT NULL
);

ALTER TABLE public.galgame_post_like ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.galgame_post_like_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

CREATE TABLE public.galgame_quiz (
    id bigint NOT NULL,
    user_id integer NOT NULL,
    category character varying(16) DEFAULT 'other'::character varying NOT NULL,
    type character varying(16) NOT NULL,
    difficulty smallint DEFAULT 1 NOT NULL,
    question text NOT NULL,
    content jsonb DEFAULT '{}'::jsonb NOT NULL,
    explanation text DEFAULT ''::text NOT NULL,
    view integer DEFAULT 0 NOT NULL,
    answer_count integer DEFAULT 0 NOT NULL,
    correct_count integer DEFAULT 0 NOT NULL,
    quality_sum integer DEFAULT 0 NOT NULL,
    quality_count integer DEFAULT 0 NOT NULL,
    created timestamp with time zone DEFAULT now() NOT NULL,
    updated timestamp with time zone DEFAULT now() NOT NULL,
    spoiler_level character varying(16) DEFAULT 'none'::character varying NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    hide_galgame boolean DEFAULT false NOT NULL,
    favorite_count integer DEFAULT 0 NOT NULL,
    view_7d integer DEFAULT 0 NOT NULL,
    view_30d integer DEFAULT 0 NOT NULL,
    status_update_time timestamp with time zone DEFAULT now() NOT NULL,
    comment_count integer DEFAULT 0 NOT NULL,
    CONSTRAINT galgame_quiz_category_check CHECK (((category)::text = ANY ((ARRAY['plot'::character varying, 'character'::character varying, 'system'::character varying, 'music'::character varying, 'voice'::character varying, 'company'::character varying, 'trivia'::character varying, 'other'::character varying])::text[]))),
    CONSTRAINT galgame_quiz_difficulty_check CHECK (((difficulty >= 1) AND (difficulty <= 10))),
    CONSTRAINT galgame_quiz_spoiler_level_check CHECK (((spoiler_level)::text = ANY ((ARRAY['none'::character varying, 'portion'::character varying, 'serious'::character varying])::text[]))),
    CONSTRAINT galgame_quiz_type_check CHECK (((type)::text = ANY ((ARRAY['single'::character varying, 'multiple'::character varying, 'judge'::character varying])::text[])))
);

COMMENT ON COLUMN public.galgame_quiz.content IS 'Type-specific payload including the correct-answer key. NEVER serialize verbatim to a client that has not answered — the read layer strips the key.';

CREATE TABLE public.galgame_quiz_answer (
    id bigint NOT NULL,
    quiz_id bigint NOT NULL,
    user_id integer NOT NULL,
    role character varying(16) DEFAULT 'answerer'::character varying NOT NULL,
    submitted jsonb,
    is_correct boolean,
    rewarded boolean DEFAULT false NOT NULL,
    quality_rating smallint,
    created timestamp with time zone DEFAULT now() NOT NULL,
    updated timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT galgame_quiz_answer_quality_rating_check CHECK (((quality_rating >= 1) AND (quality_rating <= 10))),
    CONSTRAINT galgame_quiz_answer_role_check CHECK (((role)::text = ANY ((ARRAY['author'::character varying, 'answerer'::character varying])::text[])))
);

CREATE SEQUENCE public.galgame_quiz_answer_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_quiz_answer_id_seq OWNED BY public.galgame_quiz_answer.id;

CREATE TABLE public.galgame_quiz_favorite (
    quiz_id bigint NOT NULL,
    user_id integer NOT NULL,
    created timestamp with time zone DEFAULT now() NOT NULL,
    id bigint NOT NULL
);

CREATE SEQUENCE public.galgame_quiz_favorite_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_quiz_favorite_id_seq OWNED BY public.galgame_quiz_favorite.id;

CREATE TABLE public.galgame_quiz_galgame (
    quiz_id bigint NOT NULL,
    work_id integer CONSTRAINT galgame_quiz_galgame_galgame_id_not_null NOT NULL
);

CREATE SEQUENCE public.galgame_quiz_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_quiz_id_seq OWNED BY public.galgame_quiz.id;

CREATE TABLE public.galgame_quiz_view_daily (
    entity_id bigint NOT NULL,
    day date NOT NULL,
    count integer DEFAULT 0 NOT NULL
);

CREATE TABLE public.galgame_rating (
    id integer NOT NULL,
    recommend text NOT NULL,
    overall integer NOT NULL,
    view integer DEFAULT 0 NOT NULL,
    galgame_type jsonb DEFAULT '[]'::jsonb,
    short_summary character varying(2000) DEFAULT ''::character varying NOT NULL,
    spoiler_level text DEFAULT 'none'::text NOT NULL,
    art integer DEFAULT 0 NOT NULL,
    story integer DEFAULT 0 NOT NULL,
    music integer DEFAULT 0 NOT NULL,
    "character" integer DEFAULT 0 NOT NULL,
    route integer DEFAULT 0 NOT NULL,
    system integer DEFAULT 0 NOT NULL,
    voice integer DEFAULT 0 NOT NULL,
    replay_value integer DEFAULT 0 NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL,
    user_id integer NOT NULL,
    work_id integer CONSTRAINT galgame_rating_galgame_id_not_null NOT NULL,
    like_count integer DEFAULT 0 NOT NULL,
    comment_count integer DEFAULT 0 NOT NULL,
    author_state text,
    author_completion text,
    client_id text DEFAULT ''::text NOT NULL,
    site text DEFAULT ''::text NOT NULL,
    written_here boolean DEFAULT false NOT NULL,
    short_summary_html text DEFAULT ''::text NOT NULL,
    short_summary_text text DEFAULT ''::text NOT NULL,
    short_summary_has_spoiler boolean DEFAULT false NOT NULL
);

CREATE TABLE public.galgame_rating_gone_retry (
    rating_id integer NOT NULL,
    work_id integer NOT NULL,
    parked_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE public.galgame_rating_held (
    id integer NOT NULL,
    user_id integer NOT NULL,
    work_id integer NOT NULL,
    reason text NOT NULL,
    "row" jsonb NOT NULL,
    likes jsonb DEFAULT '[]'::jsonb NOT NULL,
    held_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE SEQUENCE public.galgame_rating_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_rating_id_seq OWNED BY public.galgame_rating.id;

CREATE TABLE public.galgame_rating_like (
    id integer NOT NULL,
    galgame_rating_id integer NOT NULL,
    user_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL
);

CREATE SEQUENCE public.galgame_rating_like_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_rating_like_id_seq OWNED BY public.galgame_rating_like.id;

CREATE TABLE public.galgame_renumber_2026 (
    old_id bigint NOT NULL,
    new_id bigint NOT NULL,
    how text NOT NULL,
    created timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT galgame_renumber_2026_how_check CHECK ((how = ANY (ARRAY['curated'::text, 'claim'::text, 'unchanged'::text])))
);

CREATE TABLE public.galgame_resource (
    id integer NOT NULL,
    type text DEFAULT ''::text NOT NULL,
    language text DEFAULT ''::text NOT NULL,
    platform text DEFAULT ''::text NOT NULL,
    size character varying(107) DEFAULT ''::character varying NOT NULL,
    code character varying(1007) DEFAULT ''::character varying NOT NULL,
    password character varying(1007) DEFAULT ''::character varying NOT NULL,
    note character varying(10000) DEFAULT ''::character varying NOT NULL,
    update_time timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP CONSTRAINT galgame_resource_update_time_not_null1 NOT NULL,
    status integer DEFAULT 0 NOT NULL,
    work_id integer CONSTRAINT galgame_resource_galgame_id_not_null NOT NULL,
    user_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL,
    download integer DEFAULT 0 NOT NULL,
    provider text[] DEFAULT ARRAY[]::text[],
    edited timestamp(3) with time zone,
    view integer DEFAULT 0 NOT NULL,
    like_count integer DEFAULT 0 NOT NULL,
    provider_name jsonb DEFAULT '[]'::jsonb CONSTRAINT galgame_resource_provider_name_not_null1 NOT NULL,
    comment_count integer DEFAULT 0 NOT NULL,
    title character varying(200) DEFAULT ''::character varying NOT NULL,
    version_label character varying(64) DEFAULT ''::character varying NOT NULL,
    languages jsonb DEFAULT '[]'::jsonb NOT NULL,
    platforms jsonb DEFAULT '[]'::jsonb NOT NULL,
    runtimes jsonb DEFAULT '[]'::jsonb NOT NULL
);

CREATE TABLE public.galgame_resource_deletion (
    id bigint NOT NULL,
    resource_id integer NOT NULL,
    work_id integer NOT NULL,
    uploader_id integer NOT NULL,
    actor_id integer NOT NULL,
    reason text,
    snapshot jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE SEQUENCE public.galgame_resource_deletion_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_resource_deletion_id_seq OWNED BY public.galgame_resource_deletion.id;

CREATE SEQUENCE public.galgame_resource_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_resource_id_seq OWNED BY public.galgame_resource.id;

CREATE TABLE public.galgame_resource_like (
    id integer NOT NULL,
    user_id integer NOT NULL,
    galgame_resource_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL
);

CREATE SEQUENCE public.galgame_resource_like_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_resource_like_id_seq OWNED BY public.galgame_resource_like.id;

CREATE TABLE public.galgame_resource_link (
    id integer NOT NULL,
    url text NOT NULL,
    galgame_resource_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL,
    expired_at timestamp(3) with time zone
);

CREATE SEQUENCE public.galgame_resource_link_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_resource_link_id_seq OWNED BY public.galgame_resource_link.id;

CREATE TABLE public.galgame_resource_relocation (
    resource_id integer NOT NULL,
    work_id integer NOT NULL,
    uploader_id integer NOT NULL,
    payload jsonb NOT NULL,
    exported_at timestamp with time zone DEFAULT now() NOT NULL,
    destination_id bigint,
    destination_public boolean,
    pushed_at timestamp with time zone,
    retired_at timestamp with time zone
);

CREATE TABLE public.galgame_toolset (
    id integer NOT NULL,
    name character varying(500) DEFAULT ''::character varying NOT NULL,
    description character varying(2000) DEFAULT ''::character varying NOT NULL,
    status integer DEFAULT 0 NOT NULL,
    view integer DEFAULT 0 NOT NULL,
    type text DEFAULT ''::text NOT NULL,
    language text DEFAULT ''::text NOT NULL,
    platform text DEFAULT ''::text NOT NULL,
    homepage jsonb DEFAULT '[]'::jsonb,
    resource_update_time timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    edited timestamp(3) with time zone,
    version character varying(233) DEFAULT ''::character varying NOT NULL,
    user_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL,
    comment_count integer DEFAULT 0 NOT NULL,
    favorite_count integer DEFAULT 0 NOT NULL
);

CREATE TABLE public.galgame_toolset_alias (
    id integer NOT NULL,
    name text DEFAULT ''::text NOT NULL,
    toolset_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL
);

CREATE SEQUENCE public.galgame_toolset_alias_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_toolset_alias_id_seq OWNED BY public.galgame_toolset_alias.id;

CREATE TABLE public.galgame_toolset_contributor (
    id integer NOT NULL,
    toolset_id integer NOT NULL,
    user_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL
);

CREATE SEQUENCE public.galgame_toolset_contributor_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_toolset_contributor_id_seq OWNED BY public.galgame_toolset_contributor.id;

CREATE TABLE public.galgame_toolset_favorite (
    id bigint NOT NULL,
    toolset_id integer NOT NULL,
    user_id integer NOT NULL,
    created timestamp with time zone DEFAULT now() NOT NULL
);

CREATE SEQUENCE public.galgame_toolset_favorite_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_toolset_favorite_id_seq OWNED BY public.galgame_toolset_favorite.id;

CREATE SEQUENCE public.galgame_toolset_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_toolset_id_seq OWNED BY public.galgame_toolset.id;

CREATE TABLE public.galgame_toolset_practicality (
    id integer NOT NULL,
    rate integer DEFAULT 1 NOT NULL,
    user_id integer NOT NULL,
    toolset_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL
);

CREATE SEQUENCE public.galgame_toolset_practicality_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_toolset_practicality_id_seq OWNED BY public.galgame_toolset_practicality.id;

CREATE TABLE public.galgame_toolset_resource (
    id integer NOT NULL,
    content character varying(1007) DEFAULT ''::character varying NOT NULL,
    type text DEFAULT ''::text NOT NULL,
    code character varying(1007) DEFAULT ''::character varying NOT NULL,
    password character varying(1007) DEFAULT ''::character varying NOT NULL,
    size character varying(107) DEFAULT ''::character varying NOT NULL,
    note character varying(1007) DEFAULT ''::character varying NOT NULL,
    download integer DEFAULT 0 NOT NULL,
    status integer DEFAULT 0 NOT NULL,
    edited timestamp(3) with time zone,
    toolset_id integer NOT NULL,
    user_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL,
    artifact_uuid character varying(36) DEFAULT ''::character varying NOT NULL
);

CREATE SEQUENCE public.galgame_toolset_resource_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_toolset_resource_id_seq OWNED BY public.galgame_toolset_resource.id;

CREATE TABLE public.galgame_view_daily (
    entity_id bigint NOT NULL,
    day date NOT NULL,
    count integer DEFAULT 0 NOT NULL
);

CREATE TABLE public.galgame_website (
    id integer NOT NULL,
    name text NOT NULL,
    url text NOT NULL,
    create_time text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    icon text DEFAULT ''::text NOT NULL,
    view integer DEFAULT 0 NOT NULL,
    language text DEFAULT 'JA'::text NOT NULL,
    age_limit text DEFAULT 'all'::text NOT NULL,
    domain jsonb DEFAULT '[]'::jsonb,
    category_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL,
    user_id integer DEFAULT 2 NOT NULL,
    like_count integer DEFAULT 0 NOT NULL,
    favorite_count integer DEFAULT 0 NOT NULL,
    comment_count integer DEFAULT 0 NOT NULL,
    icon_image_hash character varying(128) DEFAULT ''::character varying NOT NULL,
    status text DEFAULT 'normal'::text NOT NULL
);

CREATE TABLE public.galgame_website_category (
    id integer CONSTRAINT galgame_website_category_id_not_null1 NOT NULL,
    name text NOT NULL,
    label text DEFAULT ''::text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL
);

CREATE SEQUENCE public.galgame_website_category_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_website_category_id_seq OWNED BY public.galgame_website_category.id;

CREATE TABLE public.galgame_website_favorite (
    user_id integer NOT NULL,
    website_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL
);

CREATE SEQUENCE public.galgame_website_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_website_id_seq OWNED BY public.galgame_website.id;

CREATE TABLE public.galgame_website_like (
    user_id integer NOT NULL,
    website_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL
);

CREATE TABLE public.galgame_website_tag (
    id integer NOT NULL,
    level integer NOT NULL,
    name text NOT NULL,
    label text DEFAULT ''::text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL,
    group_id integer
);

CREATE TABLE public.galgame_website_tag_group (
    id integer NOT NULL,
    name text NOT NULL,
    label text DEFAULT ''::text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    multi_select boolean DEFAULT false NOT NULL,
    created timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

CREATE SEQUENCE public.galgame_website_tag_group_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_website_tag_group_id_seq OWNED BY public.galgame_website_tag_group.id;

CREATE SEQUENCE public.galgame_website_tag_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.galgame_website_tag_id_seq OWNED BY public.galgame_website_tag.id;

CREATE TABLE public.galgame_website_tag_relation (
    galgame_website_id integer NOT NULL,
    galgame_website_tag_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL
);

CREATE TABLE public.kungal_user_state (
    user_id integer NOT NULL,
    moemoepoint integer DEFAULT 7 NOT NULL,
    daily_check_in integer DEFAULT 0 NOT NULL,
    daily_image_count integer DEFAULT 0 NOT NULL,
    daily_toolset_upload_count integer DEFAULT 0 NOT NULL,
    created timestamp(6) with time zone DEFAULT now() NOT NULL,
    updated timestamp(6) with time zone DEFAULT now() NOT NULL,
    daily_toolset_upload_bytes bigint DEFAULT 0 NOT NULL,
    muted_notification_types jsonb DEFAULT '[]'::jsonb NOT NULL,
    is_profile_sign_in_required boolean DEFAULT false NOT NULL
);

CREATE TABLE public.message (
    id integer NOT NULL,
    content text DEFAULT ''::character varying NOT NULL,
    link character varying(100) DEFAULT ''::character varying NOT NULL,
    status text DEFAULT 'unread'::text NOT NULL,
    type text NOT NULL,
    sender_id integer NOT NULL,
    receiver_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL,
    community_notification_id bigint,
    community_seq bigint,
    community_thread_id bigint,
    community_post_number integer,
    item_count integer DEFAULT 1 NOT NULL,
    actor_count integer DEFAULT 1 NOT NULL,
    subject_kind text,
    subject_id bigint,
    root_kind text,
    root_id bigint,
    is_suppressed boolean DEFAULT false NOT NULL
);

CREATE SEQUENCE public.message_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.message_id_seq OWNED BY public.message.id;

CREATE TABLE public.permission_audit_log (
    id bigint NOT NULL,
    operator_id integer NOT NULL,
    subject_kind text NOT NULL,
    subject text NOT NULL,
    action text NOT NULL,
    before_rows jsonb DEFAULT '[]'::jsonb NOT NULL,
    after_rows jsonb DEFAULT '[]'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT permission_audit_log_action_check CHECK ((action = ANY (ARRAY['replace'::text, 'reset'::text]))),
    CONSTRAINT permission_audit_log_subject_kind_check CHECK ((subject_kind = ANY (ARRAY['role'::text, 'user'::text])))
);

CREATE SEQUENCE public.permission_audit_log_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.permission_audit_log_id_seq OWNED BY public.permission_audit_log.id;

CREATE TABLE public.resource_comment_community_map (
    source character varying(16) NOT NULL,
    old_id integer NOT NULL,
    thread_id bigint NOT NULL,
    post_id bigint NOT NULL
);

CREATE TABLE public.role_permission_override (
    role text NOT NULL,
    permission text NOT NULL,
    effect text NOT NULL,
    updated_by integer DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT role_permission_override_effect_check CHECK ((effect = ANY (ARRAY['grant'::text, 'revoke'::text])))
);

CREATE TABLE public.site_setting (
    key text NOT NULL,
    value jsonb NOT NULL,
    updated_by integer,
    updated timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

CREATE TABLE public.todo (
    id integer NOT NULL,
    status integer DEFAULT 0 NOT NULL,
    completed_time timestamp(3) with time zone,
    user_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL,
    type text DEFAULT 'forum'::text NOT NULL,
    content text DEFAULT ''::text NOT NULL,
    claimed_user_id integer
);

CREATE SEQUENCE public.todo_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.todo_id_seq OWNED BY public.todo.id;

CREATE TABLE public.toolset_upload (
    artifact_uuid character varying(36) NOT NULL,
    toolset_id integer NOT NULL,
    user_id integer NOT NULL,
    filename character varying(1007) NOT NULL,
    file_size bigint NOT NULL,
    created timestamp with time zone DEFAULT now() NOT NULL,
    completed_at timestamp with time zone
);

CREATE TABLE public.topic (
    id integer NOT NULL,
    title character varying(233) NOT NULL,
    content text NOT NULL,
    view integer DEFAULT 0 NOT NULL,
    status integer DEFAULT 0 NOT NULL,
    category text NOT NULL,
    tag text[],
    status_update_time timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    edited timestamp(3) with time zone,
    upvote_time timestamp(3) with time zone,
    user_id integer NOT NULL,
    best_answer_id integer,
    pinned_reply_id integer,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL,
    is_nsfw boolean DEFAULT false NOT NULL,
    like_count integer DEFAULT 0 NOT NULL,
    dislike_count integer DEFAULT 0 NOT NULL,
    reply_count integer DEFAULT 0 NOT NULL,
    comment_count integer DEFAULT 0 NOT NULL,
    favorite_count integer DEFAULT 0 NOT NULL,
    upvote_count integer DEFAULT 0 NOT NULL,
    cover_images text DEFAULT ''::text NOT NULL,
    view_7d integer DEFAULT 0 NOT NULL,
    view_30d integer DEFAULT 0 NOT NULL,
    hidden_by text DEFAULT ''::text NOT NULL,
    access_scope text DEFAULT 'public'::text NOT NULL,
    last_reply_floor integer DEFAULT 0 NOT NULL,
    ai_summary text,
    ai_summary_model text DEFAULT ''::text NOT NULL,
    ai_summary_at timestamp(3) with time zone,
    ai_summary_drift integer DEFAULT 0 NOT NULL,
    is_entity_cover_blurred boolean DEFAULT false NOT NULL,
    CONSTRAINT topic_status_check CHECK ((status = ANY (ARRAY[0, 1])))
);

COMMENT ON COLUMN public.topic.cover_images IS 'Optional 1..9 cover images for the feed card, stored as a JSON array of /image/<hash> content tokens (see migration 029 + cron/reference_ping.go). '''' = none.';

CREATE TABLE public.topic_access_grant (
    topic_id integer NOT NULL,
    subject_type text NOT NULL,
    subject_value text NOT NULL
);

CREATE TABLE public.topic_classification (
    topic_id integer NOT NULL,
    section text NOT NULL,
    source text NOT NULL,
    model text DEFAULT ''::text NOT NULL,
    reason text DEFAULT ''::text NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT topic_classification_source_check CHECK ((source = ANY (ARRAY['model'::text, 'fallback'::text, 'backfill'::text])))
);

CREATE TABLE public.topic_comment (
    id integer NOT NULL,
    content character varying(1007) DEFAULT ''::character varying NOT NULL,
    topic_id integer NOT NULL,
    topic_reply_id integer NOT NULL,
    user_id integer NOT NULL,
    target_user_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL,
    edited timestamp with time zone,
    parent_comment_id integer,
    status smallint DEFAULT 0 NOT NULL
);

CREATE SEQUENCE public.topic_comment_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.topic_comment_id_seq OWNED BY public.topic_comment.id;

CREATE TABLE public.topic_comment_like (
    id integer NOT NULL,
    topic_comment_id integer NOT NULL,
    user_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL
);

CREATE SEQUENCE public.topic_comment_like_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.topic_comment_like_id_seq OWNED BY public.topic_comment_like.id;

CREATE TABLE public.topic_draft (
    id bigint NOT NULL,
    user_id integer NOT NULL,
    title character varying(233) DEFAULT ''::character varying NOT NULL,
    content text DEFAULT ''::text NOT NULL,
    category character varying(32) DEFAULT ''::character varying NOT NULL,
    sections text DEFAULT ''::text NOT NULL,
    cover_images text DEFAULT ''::text NOT NULL,
    is_nsfw boolean DEFAULT false NOT NULL,
    created timestamp with time zone DEFAULT now() NOT NULL,
    updated timestamp with time zone DEFAULT now() NOT NULL,
    polls jsonb DEFAULT '[]'::jsonb NOT NULL,
    lotteries jsonb DEFAULT '[]'::jsonb NOT NULL,
    prize_image_hashes jsonb DEFAULT '[]'::jsonb NOT NULL,
    is_entity_cover_blurred boolean DEFAULT false NOT NULL
);

COMMENT ON COLUMN public.topic_draft.cover_images IS 'Draft cover images as a JSON array of /image/<hash> tokens in text, kept alive by cron/reference_ping.go (see migration 029). '''' = none.';

CREATE SEQUENCE public.topic_draft_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.topic_draft_id_seq OWNED BY public.topic_draft.id;

CREATE TABLE public.topic_favorite (
    id integer NOT NULL,
    topic_id integer NOT NULL,
    user_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL
);

CREATE SEQUENCE public.topic_favorite_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.topic_favorite_id_seq OWNED BY public.topic_favorite.id;

CREATE SEQUENCE public.topic_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.topic_id_seq OWNED BY public.topic.id;

CREATE TABLE public.topic_lottery (
    id integer NOT NULL,
    topic_id integer NOT NULL,
    user_id integer NOT NULL,
    title character varying(100) NOT NULL,
    description character varying(1000) DEFAULT ''::character varying NOT NULL,
    entry_mode text DEFAULT 'signup'::text NOT NULL,
    floor_rule text DEFAULT ''::text NOT NULL,
    draw_mode text DEFAULT 'deadline'::text NOT NULL,
    draw_threshold integer DEFAULT 0 NOT NULL,
    deadline timestamp with time zone,
    min_account_age_days integer DEFAULT 0 NOT NULL,
    min_moemoepoint integer DEFAULT 0 NOT NULL,
    show_entrants boolean DEFAULT true NOT NULL,
    status text DEFAULT 'open'::text NOT NULL,
    seed_hash text DEFAULT ''::text NOT NULL,
    seed text DEFAULT ''::text NOT NULL,
    entry_count integer DEFAULT 0 NOT NULL,
    drawn_at timestamp with time zone,
    created timestamp with time zone DEFAULT now() NOT NULL,
    updated timestamp with time zone DEFAULT now() NOT NULL,
    point_escrow integer DEFAULT 0 NOT NULL
);

COMMENT ON COLUMN public.topic_lottery.seed IS 'Empty until the draw. Publishing it early would let the author compute the winners before entries close.';

CREATE TABLE public.topic_lottery_code (
    id integer NOT NULL,
    lottery_id integer NOT NULL,
    prize_id integer NOT NULL,
    secret text NOT NULL,
    claimed_by integer DEFAULT 0 NOT NULL,
    claimed_at timestamp with time zone,
    created timestamp with time zone DEFAULT now() NOT NULL
);

COMMENT ON TABLE public.topic_lottery_code IS 'Escrowed activation codes, AES-GCM sealed. Never join this into a list or detail response: Nuxt serialises every fetched payload into the SSR __NUXT__ blob, so one leak into a DTO publishes every code in the page source. The only read path is the authenticated claim endpoint.';

CREATE SEQUENCE public.topic_lottery_code_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.topic_lottery_code_id_seq OWNED BY public.topic_lottery_code.id;

CREATE TABLE public.topic_lottery_entry (
    id integer NOT NULL,
    lottery_id integer NOT NULL,
    user_id integer NOT NULL,
    reply_floor integer DEFAULT 0 NOT NULL,
    prize_id integer DEFAULT 0 NOT NULL,
    code_id integer DEFAULT 0 NOT NULL,
    rank_key text DEFAULT ''::text NOT NULL,
    fulfillment text DEFAULT ''::text NOT NULL,
    won_at timestamp with time zone,
    created timestamp with time zone DEFAULT now() NOT NULL,
    updated timestamp with time zone DEFAULT now() NOT NULL,
    claim_deadline timestamp with time zone,
    point_awarded integer DEFAULT 0 NOT NULL
);

COMMENT ON COLUMN public.topic_lottery_entry.point_awarded IS 'What this winner actually received, stamped at draw time. Zero for every non-point prize.';

CREATE SEQUENCE public.topic_lottery_entry_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.topic_lottery_entry_id_seq OWNED BY public.topic_lottery_entry.id;

CREATE SEQUENCE public.topic_lottery_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.topic_lottery_id_seq OWNED BY public.topic_lottery.id;

CREATE TABLE public.topic_lottery_prize (
    id integer NOT NULL,
    lottery_id integer NOT NULL,
    name character varying(100) NOT NULL,
    description character varying(500) DEFAULT ''::character varying NOT NULL,
    delivery text DEFAULT 'manual'::text NOT NULL,
    point_amount integer DEFAULT 0 NOT NULL,
    slots integer DEFAULT 1 NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    created timestamp with time zone DEFAULT now() NOT NULL,
    updated timestamp with time zone DEFAULT now() NOT NULL,
    point_mode text DEFAULT 'fixed'::text NOT NULL,
    image_hashes jsonb DEFAULT '[]'::jsonb NOT NULL,
    nsfw_hashes jsonb DEFAULT '[]'::jsonb NOT NULL
);

COMMENT ON COLUMN public.topic_lottery_prize.point_mode IS 'fixed: point_amount per winner. split/random: point_amount is a pool shared by this prize''s winners.';

COMMENT ON COLUMN public.topic_lottery_prize.nsfw_hashes IS 'Subset of image_hashes the author marked as adult content. Their URLs are withheld from readers whose content setting is SFW.';

CREATE SEQUENCE public.topic_lottery_prize_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.topic_lottery_prize_id_seq OWNED BY public.topic_lottery_prize.id;

CREATE TABLE public.topic_poll (
    id integer NOT NULL,
    title character varying(100) NOT NULL,
    description character varying(500) DEFAULT ''::character varying NOT NULL,
    type text DEFAULT 'single'::text NOT NULL,
    min_choice integer DEFAULT 1 NOT NULL,
    max_choice integer DEFAULT 1 NOT NULL,
    deadline timestamp(3) with time zone,
    status text DEFAULT 'open'::text NOT NULL,
    notification_sent boolean DEFAULT false NOT NULL,
    result_visibility text DEFAULT 'always'::text NOT NULL,
    is_anonymous boolean DEFAULT false NOT NULL,
    can_change_vote boolean DEFAULT true NOT NULL,
    topic_id integer NOT NULL,
    user_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL
);

CREATE SEQUENCE public.topic_poll_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.topic_poll_id_seq OWNED BY public.topic_poll.id;

CREATE TABLE public.topic_poll_option (
    id integer NOT NULL,
    text character varying(100) NOT NULL,
    poll_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL,
    vote_count integer DEFAULT 0 NOT NULL,
    "position" integer DEFAULT 0 NOT NULL
);

CREATE SEQUENCE public.topic_poll_option_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.topic_poll_option_id_seq OWNED BY public.topic_poll_option.id;

CREATE TABLE public.topic_poll_vote (
    id integer NOT NULL,
    poll_id integer NOT NULL,
    option_id integer NOT NULL,
    user_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL
);

CREATE SEQUENCE public.topic_poll_vote_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.topic_poll_vote_id_seq OWNED BY public.topic_poll_vote.id;

CREATE TABLE public.topic_reaction (
    id integer NOT NULL,
    topic_id integer NOT NULL,
    user_id integer NOT NULL,
    reaction character varying(32) NOT NULL,
    created timestamp with time zone DEFAULT now() NOT NULL
);

CREATE SEQUENCE public.topic_reaction_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.topic_reaction_id_seq OWNED BY public.topic_reaction.id;

CREATE TABLE public.topic_reply (
    id integer NOT NULL,
    content text DEFAULT ''::text NOT NULL,
    floor integer DEFAULT 0 NOT NULL,
    edited timestamp(3) with time zone,
    user_id integer NOT NULL,
    topic_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL,
    like_count integer DEFAULT 0 NOT NULL,
    dislike_count integer DEFAULT 0 NOT NULL,
    status smallint DEFAULT 0 NOT NULL
);

CREATE SEQUENCE public.topic_reply_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.topic_reply_id_seq OWNED BY public.topic_reply.id;

CREATE TABLE public.topic_reply_reaction (
    id integer NOT NULL,
    topic_reply_id integer NOT NULL,
    user_id integer NOT NULL,
    reaction character varying(32) NOT NULL,
    created timestamp with time zone DEFAULT now() NOT NULL
);

CREATE SEQUENCE public.topic_reply_reaction_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.topic_reply_reaction_id_seq OWNED BY public.topic_reply_reaction.id;

CREATE TABLE public.topic_section (
    id integer NOT NULL,
    name text NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL,
    group_id integer,
    label text DEFAULT ''::text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    icon text DEFAULT 'lucide:hash'::text NOT NULL,
    color text DEFAULT 'default'::text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    is_archived boolean DEFAULT false NOT NULL,
    costs_moemoepoint boolean DEFAULT false NOT NULL,
    hidden_from_feeds boolean DEFAULT false NOT NULL,
    banner_image_hash text DEFAULT ''::text NOT NULL,
    mascot_image_hashes jsonb DEFAULT '[]'::jsonb NOT NULL
);

CREATE TABLE public.topic_section_group (
    id integer NOT NULL,
    key text NOT NULL,
    label text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    legacy_category text NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT topic_section_group_legacy_category_check CHECK ((legacy_category = ANY (ARRAY['galgame'::text, 'technique'::text, 'others'::text])))
);

CREATE SEQUENCE public.topic_section_group_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.topic_section_group_id_seq OWNED BY public.topic_section_group.id;

CREATE SEQUENCE public.topic_section_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.topic_section_id_seq OWNED BY public.topic_section.id;

CREATE TABLE public.topic_section_legacy_relation (
    topic_id integer NOT NULL,
    name text NOT NULL,
    "position" smallint NOT NULL
);

CREATE TABLE public.topic_section_relation (
    topic_id integer NOT NULL,
    topic_section_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL,
    "position" smallint DEFAULT 0 NOT NULL
);

CREATE TABLE public.topic_section_request (
    id integer NOT NULL,
    topic_id integer NOT NULL,
    requested_by integer,
    from_section text NOT NULL,
    to_section text NOT NULL,
    reason text DEFAULT ''::text NOT NULL,
    state text DEFAULT 'pending'::text NOT NULL,
    decided_by integer,
    decided_at timestamp(3) with time zone,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT topic_section_request_state_check CHECK ((state = ANY (ARRAY['pending'::text, 'approved'::text, 'rejected'::text])))
);

CREATE SEQUENCE public.topic_section_request_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.topic_section_request_id_seq OWNED BY public.topic_section_request.id;

CREATE TABLE public.topic_subscription (
    user_id integer NOT NULL,
    topic_id integer NOT NULL,
    notification_level text NOT NULL,
    last_read_floor integer DEFAULT 0 NOT NULL,
    activity_at timestamp with time zone DEFAULT now() NOT NULL,
    notice_message_id integer,
    notice_from_floor integer,
    created timestamp with time zone DEFAULT now() NOT NULL,
    updated timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT topic_subscription_notification_level_check CHECK ((notification_level = ANY (ARRAY['watching'::text, 'muted'::text])))
);

CREATE TABLE public.topic_upvote (
    id integer NOT NULL,
    topic_id integer NOT NULL,
    user_id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL,
    description character varying(30) DEFAULT ''::character varying NOT NULL
);

CREATE SEQUENCE public.topic_upvote_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.topic_upvote_id_seq OWNED BY public.topic_upvote.id;

CREATE TABLE public.topic_view_daily (
    entity_id bigint NOT NULL,
    day date NOT NULL,
    count integer DEFAULT 0 NOT NULL
);

CREATE TABLE public.trust_disposition_applied (
    disposition_id bigint NOT NULL,
    action smallint NOT NULL,
    applied_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE public.update_log (
    id integer NOT NULL,
    type text NOT NULL,
    version text DEFAULT ''::text NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL,
    user_id integer DEFAULT 2 NOT NULL,
    content text DEFAULT ''::text NOT NULL
);

CREATE SEQUENCE public.update_log_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.update_log_id_seq OWNED BY public.update_log.id;

CREATE TABLE public."user" (
    id integer NOT NULL,
    created timestamp(3) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated timestamp(3) with time zone NOT NULL
);

CREATE SEQUENCE public.user_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.user_id_seq OWNED BY public."user".id;

CREATE TABLE public.user_permission_override (
    user_id integer NOT NULL,
    permission text NOT NULL,
    effect text NOT NULL,
    updated_by integer DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT user_permission_override_effect_check CHECK ((effect = ANY (ARRAY['grant'::text, 'revoke'::text])))
);

CREATE TABLE public.user_purge_archive (
    id bigint NOT NULL,
    purge_id uuid NOT NULL,
    target_user_id integer NOT NULL,
    operator_id integer NOT NULL,
    table_name text NOT NULL,
    operation text NOT NULL,
    row_pk jsonb NOT NULL,
    row_data jsonb NOT NULL,
    new_values jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    restored_at timestamp with time zone,
    CONSTRAINT user_purge_archive_operation_check CHECK ((operation = ANY (ARRAY['delete'::text, 'update'::text, 'insert'::text])))
);

CREATE SEQUENCE public.user_purge_archive_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.user_purge_archive_id_seq OWNED BY public.user_purge_archive.id;

ALTER TABLE ONLY public.chat_message ALTER COLUMN id SET DEFAULT nextval('public.chat_message_id_seq'::regclass);

ALTER TABLE ONLY public.chat_message_read_by ALTER COLUMN id SET DEFAULT nextval('public.chat_message_read_by_id_seq'::regclass);

ALTER TABLE ONLY public.chat_room ALTER COLUMN id SET DEFAULT nextval('public.chat_room_id_seq'::regclass);

ALTER TABLE ONLY public.chat_room_participant ALTER COLUMN id SET DEFAULT nextval('public.chat_room_participant_id_seq'::regclass);

ALTER TABLE ONLY public.config_secret_audit ALTER COLUMN id SET DEFAULT nextval('public.config_secret_audit_id_seq'::regclass);

ALTER TABLE ONLY public.doc_article ALTER COLUMN id SET DEFAULT nextval('public.doc_article_id_seq'::regclass);

ALTER TABLE ONLY public.doc_category ALTER COLUMN id SET DEFAULT nextval('public.doc_category_id_seq'::regclass);

ALTER TABLE ONLY public.feed_activity ALTER COLUMN id SET DEFAULT nextval('public.feed_activity_id_seq'::regclass);

ALTER TABLE ONLY public.friend_link ALTER COLUMN id SET DEFAULT nextval('public.friend_link_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_activity ALTER COLUMN id SET DEFAULT nextval('public.galgame_activity_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_collection ALTER COLUMN id SET DEFAULT nextval('public.galgame_collection_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_contributor ALTER COLUMN id SET DEFAULT nextval('public.galgame_contributor_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_like ALTER COLUMN id SET DEFAULT nextval('public.galgame_like_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_merge_discarded ALTER COLUMN id SET DEFAULT nextval('public.galgame_merge_discarded_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_merge_fold ALTER COLUMN id SET DEFAULT nextval('public.galgame_merge_fold_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_merge_fold_row ALTER COLUMN id SET DEFAULT nextval('public.galgame_merge_fold_row_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_quiz ALTER COLUMN id SET DEFAULT nextval('public.galgame_quiz_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_quiz_answer ALTER COLUMN id SET DEFAULT nextval('public.galgame_quiz_answer_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_quiz_favorite ALTER COLUMN id SET DEFAULT nextval('public.galgame_quiz_favorite_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_rating_like ALTER COLUMN id SET DEFAULT nextval('public.galgame_rating_like_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_resource ALTER COLUMN id SET DEFAULT nextval('public.galgame_resource_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_resource_deletion ALTER COLUMN id SET DEFAULT nextval('public.galgame_resource_deletion_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_resource_like ALTER COLUMN id SET DEFAULT nextval('public.galgame_resource_like_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_resource_link ALTER COLUMN id SET DEFAULT nextval('public.galgame_resource_link_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_toolset ALTER COLUMN id SET DEFAULT nextval('public.galgame_toolset_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_toolset_alias ALTER COLUMN id SET DEFAULT nextval('public.galgame_toolset_alias_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_toolset_contributor ALTER COLUMN id SET DEFAULT nextval('public.galgame_toolset_contributor_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_toolset_favorite ALTER COLUMN id SET DEFAULT nextval('public.galgame_toolset_favorite_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_toolset_practicality ALTER COLUMN id SET DEFAULT nextval('public.galgame_toolset_practicality_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_toolset_resource ALTER COLUMN id SET DEFAULT nextval('public.galgame_toolset_resource_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_website ALTER COLUMN id SET DEFAULT nextval('public.galgame_website_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_website_category ALTER COLUMN id SET DEFAULT nextval('public.galgame_website_category_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_website_tag ALTER COLUMN id SET DEFAULT nextval('public.galgame_website_tag_id_seq'::regclass);

ALTER TABLE ONLY public.galgame_website_tag_group ALTER COLUMN id SET DEFAULT nextval('public.galgame_website_tag_group_id_seq'::regclass);

ALTER TABLE ONLY public.message ALTER COLUMN id SET DEFAULT nextval('public.message_id_seq'::regclass);

ALTER TABLE ONLY public.permission_audit_log ALTER COLUMN id SET DEFAULT nextval('public.permission_audit_log_id_seq'::regclass);

ALTER TABLE ONLY public.todo ALTER COLUMN id SET DEFAULT nextval('public.todo_id_seq'::regclass);

ALTER TABLE ONLY public.topic ALTER COLUMN id SET DEFAULT nextval('public.topic_id_seq'::regclass);

ALTER TABLE ONLY public.topic_comment ALTER COLUMN id SET DEFAULT nextval('public.topic_comment_id_seq'::regclass);

ALTER TABLE ONLY public.topic_comment_like ALTER COLUMN id SET DEFAULT nextval('public.topic_comment_like_id_seq'::regclass);

ALTER TABLE ONLY public.topic_draft ALTER COLUMN id SET DEFAULT nextval('public.topic_draft_id_seq'::regclass);

ALTER TABLE ONLY public.topic_favorite ALTER COLUMN id SET DEFAULT nextval('public.topic_favorite_id_seq'::regclass);

ALTER TABLE ONLY public.topic_lottery ALTER COLUMN id SET DEFAULT nextval('public.topic_lottery_id_seq'::regclass);

ALTER TABLE ONLY public.topic_lottery_code ALTER COLUMN id SET DEFAULT nextval('public.topic_lottery_code_id_seq'::regclass);

ALTER TABLE ONLY public.topic_lottery_entry ALTER COLUMN id SET DEFAULT nextval('public.topic_lottery_entry_id_seq'::regclass);

ALTER TABLE ONLY public.topic_lottery_prize ALTER COLUMN id SET DEFAULT nextval('public.topic_lottery_prize_id_seq'::regclass);

ALTER TABLE ONLY public.topic_poll ALTER COLUMN id SET DEFAULT nextval('public.topic_poll_id_seq'::regclass);

ALTER TABLE ONLY public.topic_poll_option ALTER COLUMN id SET DEFAULT nextval('public.topic_poll_option_id_seq'::regclass);

ALTER TABLE ONLY public.topic_poll_vote ALTER COLUMN id SET DEFAULT nextval('public.topic_poll_vote_id_seq'::regclass);

ALTER TABLE ONLY public.topic_reaction ALTER COLUMN id SET DEFAULT nextval('public.topic_reaction_id_seq'::regclass);

ALTER TABLE ONLY public.topic_reply ALTER COLUMN id SET DEFAULT nextval('public.topic_reply_id_seq'::regclass);

ALTER TABLE ONLY public.topic_reply_reaction ALTER COLUMN id SET DEFAULT nextval('public.topic_reply_reaction_id_seq'::regclass);

ALTER TABLE ONLY public.topic_section ALTER COLUMN id SET DEFAULT nextval('public.topic_section_id_seq'::regclass);

ALTER TABLE ONLY public.topic_section_group ALTER COLUMN id SET DEFAULT nextval('public.topic_section_group_id_seq'::regclass);

ALTER TABLE ONLY public.topic_section_request ALTER COLUMN id SET DEFAULT nextval('public.topic_section_request_id_seq'::regclass);

ALTER TABLE ONLY public.topic_upvote ALTER COLUMN id SET DEFAULT nextval('public.topic_upvote_id_seq'::regclass);

ALTER TABLE ONLY public.update_log ALTER COLUMN id SET DEFAULT nextval('public.update_log_id_seq'::regclass);

ALTER TABLE ONLY public."user" ALTER COLUMN id SET DEFAULT nextval('public.user_id_seq'::regclass);

ALTER TABLE ONLY public.user_purge_archive ALTER COLUMN id SET DEFAULT nextval('public.user_purge_archive_id_seq'::regclass);

ALTER TABLE ONLY public.activity_push_queue
    ADD CONSTRAINT activity_push_queue_pkey PRIMARY KEY (type, source_id);

ALTER TABLE ONLY public.activity_push_sent
    ADD CONSTRAINT activity_push_sent_pkey PRIMARY KEY (type, source_id);

ALTER TABLE ONLY public.anchor_presentation_queue
    ADD CONSTRAINT anchor_presentation_queue_pkey PRIMARY KEY (anchor_kind, anchor_id);

ALTER TABLE ONLY public.anchor_presentation_sent
    ADD CONSTRAINT anchor_presentation_sent_pkey PRIMARY KEY (anchor_kind, anchor_id);

ALTER TABLE ONLY public.annual_recap
    ADD CONSTRAINT annual_recap_pkey PRIMARY KEY (user_id, year);

ALTER TABLE ONLY public.annual_recap_site
    ADD CONSTRAINT annual_recap_site_pkey PRIMARY KEY (year);

ALTER TABLE ONLY public.chat_message
    ADD CONSTRAINT chat_message_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.chat_message_read_by
    ADD CONSTRAINT chat_message_read_by_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.chat_room_participant
    ADD CONSTRAINT chat_room_participant_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.chat_room
    ADD CONSTRAINT chat_room_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.config_secret_audit
    ADD CONSTRAINT config_secret_audit_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.config_secret
    ADD CONSTRAINT config_secret_pkey PRIMARY KEY (key);

ALTER TABLE ONLY public.dlsite_store_link
    ADD CONSTRAINT dlsite_store_link_pkey PRIMARY KEY (product_id);

ALTER TABLE ONLY public.doc_article
    ADD CONSTRAINT doc_article_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.doc_category
    ADD CONSTRAINT doc_category_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.feed_activity
    ADD CONSTRAINT feed_activity_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.feed_activity
    ADD CONSTRAINT feed_activity_type_source_id_key UNIQUE (type, source_id);

ALTER TABLE ONLY public.friend_link
    ADD CONSTRAINT friend_link_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_activity
    ADD CONSTRAINT galgame_activity_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_activity
    ADD CONSTRAINT galgame_activity_wiki_revision_id_key UNIQUE (wiki_revision_id);

ALTER TABLE ONLY public.galgame_collection
    ADD CONSTRAINT galgame_collection_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_collection_view
    ADD CONSTRAINT galgame_collection_view_pkey PRIMARY KEY (catalog_folder_id);

ALTER TABLE ONLY public.galgame_comment_community_map
    ADD CONSTRAINT galgame_comment_community_map_pkey PRIMARY KEY (old_comment_id);

ALTER TABLE ONLY public.galgame_contributor
    ADD CONSTRAINT galgame_contributor_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_like
    ADD CONSTRAINT galgame_like_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_merge_discarded
    ADD CONSTRAINT galgame_merge_discarded_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_merge_fold
    ADD CONSTRAINT galgame_merge_fold_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_merge_fold_row
    ADD CONSTRAINT galgame_merge_fold_row_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame
    ADD CONSTRAINT galgame_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_post_like
    ADD CONSTRAINT galgame_post_like_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_quiz_answer
    ADD CONSTRAINT galgame_quiz_answer_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_quiz_answer
    ADD CONSTRAINT galgame_quiz_answer_quiz_id_user_id_key UNIQUE (quiz_id, user_id);

ALTER TABLE ONLY public.galgame_quiz_favorite
    ADD CONSTRAINT galgame_quiz_favorite_pkey PRIMARY KEY (quiz_id, user_id);

ALTER TABLE ONLY public.galgame_quiz_galgame
    ADD CONSTRAINT galgame_quiz_galgame_pkey PRIMARY KEY (quiz_id, work_id);

ALTER TABLE ONLY public.galgame_quiz
    ADD CONSTRAINT galgame_quiz_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_quiz_view_daily
    ADD CONSTRAINT galgame_quiz_view_daily_pkey PRIMARY KEY (entity_id, day);

ALTER TABLE ONLY public.galgame_rating_gone_retry
    ADD CONSTRAINT galgame_rating_gone_retry_pkey PRIMARY KEY (rating_id);

ALTER TABLE ONLY public.galgame_rating_held
    ADD CONSTRAINT galgame_rating_held_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_rating_like
    ADD CONSTRAINT galgame_rating_like_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_rating
    ADD CONSTRAINT galgame_rating_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_renumber_2026
    ADD CONSTRAINT galgame_renumber_2026_pkey PRIMARY KEY (old_id);

ALTER TABLE ONLY public.galgame_resource_deletion
    ADD CONSTRAINT galgame_resource_deletion_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_resource_like
    ADD CONSTRAINT galgame_resource_like_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_resource_link
    ADD CONSTRAINT galgame_resource_link_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_resource
    ADD CONSTRAINT galgame_resource_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_resource_relocation
    ADD CONSTRAINT galgame_resource_relocation_pkey PRIMARY KEY (resource_id);

ALTER TABLE ONLY public.galgame_toolset_alias
    ADD CONSTRAINT galgame_toolset_alias_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_toolset_contributor
    ADD CONSTRAINT galgame_toolset_contributor_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_toolset_favorite
    ADD CONSTRAINT galgame_toolset_favorite_id_key UNIQUE (id);

ALTER TABLE ONLY public.galgame_toolset_favorite
    ADD CONSTRAINT galgame_toolset_favorite_pkey PRIMARY KEY (toolset_id, user_id);

ALTER TABLE ONLY public.galgame_toolset
    ADD CONSTRAINT galgame_toolset_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_toolset_practicality
    ADD CONSTRAINT galgame_toolset_practicality_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_toolset_resource
    ADD CONSTRAINT galgame_toolset_resource_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_view_daily
    ADD CONSTRAINT galgame_view_daily_pkey PRIMARY KEY (entity_id, day);

ALTER TABLE ONLY public.galgame_website_category
    ADD CONSTRAINT galgame_website_category_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_website_favorite
    ADD CONSTRAINT galgame_website_favorite_pkey PRIMARY KEY (user_id, website_id);

ALTER TABLE ONLY public.galgame_website_like
    ADD CONSTRAINT galgame_website_like_pkey PRIMARY KEY (user_id, website_id);

ALTER TABLE ONLY public.galgame_website
    ADD CONSTRAINT galgame_website_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_website_tag_group
    ADD CONSTRAINT galgame_website_tag_group_name_key UNIQUE (name);

ALTER TABLE ONLY public.galgame_website_tag_group
    ADD CONSTRAINT galgame_website_tag_group_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_website_tag
    ADD CONSTRAINT galgame_website_tag_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_website_tag_relation
    ADD CONSTRAINT galgame_website_tag_relation_pkey PRIMARY KEY (galgame_website_id, galgame_website_tag_id);

ALTER TABLE ONLY public.kungal_user_state
    ADD CONSTRAINT kungal_user_state_pkey PRIMARY KEY (user_id);

ALTER TABLE ONLY public.message
    ADD CONSTRAINT message_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.permission_audit_log
    ADD CONSTRAINT permission_audit_log_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.resource_comment_community_map
    ADD CONSTRAINT resource_comment_community_map_pkey PRIMARY KEY (source, old_id);

ALTER TABLE ONLY public.role_permission_override
    ADD CONSTRAINT role_permission_override_pkey PRIMARY KEY (role, permission);

ALTER TABLE ONLY public.site_setting
    ADD CONSTRAINT site_setting_pkey PRIMARY KEY (key);

ALTER TABLE ONLY public.todo
    ADD CONSTRAINT todo_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.toolset_upload
    ADD CONSTRAINT toolset_upload_pkey PRIMARY KEY (artifact_uuid);

ALTER TABLE ONLY public.topic_access_grant
    ADD CONSTRAINT topic_access_grant_pkey PRIMARY KEY (topic_id, subject_type, subject_value);

ALTER TABLE ONLY public.topic_classification
    ADD CONSTRAINT topic_classification_pkey PRIMARY KEY (topic_id);

ALTER TABLE ONLY public.topic_comment_like
    ADD CONSTRAINT topic_comment_like_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.topic_comment
    ADD CONSTRAINT topic_comment_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.topic_draft
    ADD CONSTRAINT topic_draft_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.topic_favorite
    ADD CONSTRAINT topic_favorite_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.topic_lottery_code
    ADD CONSTRAINT topic_lottery_code_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.topic_lottery_entry
    ADD CONSTRAINT topic_lottery_entry_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.topic_lottery
    ADD CONSTRAINT topic_lottery_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.topic_lottery_prize
    ADD CONSTRAINT topic_lottery_prize_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.topic
    ADD CONSTRAINT topic_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.topic_poll_option
    ADD CONSTRAINT topic_poll_option_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.topic_poll
    ADD CONSTRAINT topic_poll_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.topic_poll_vote
    ADD CONSTRAINT topic_poll_vote_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.topic_reaction
    ADD CONSTRAINT topic_reaction_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.topic_reply
    ADD CONSTRAINT topic_reply_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.topic_reply_reaction
    ADD CONSTRAINT topic_reply_reaction_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.topic_section_group
    ADD CONSTRAINT topic_section_group_key_key UNIQUE (key);

ALTER TABLE ONLY public.topic_section_group
    ADD CONSTRAINT topic_section_group_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.topic_section_legacy_relation
    ADD CONSTRAINT topic_section_legacy_relation_pkey PRIMARY KEY (topic_id, name);

ALTER TABLE ONLY public.topic_section
    ADD CONSTRAINT topic_section_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.topic_section_relation
    ADD CONSTRAINT topic_section_relation_pkey PRIMARY KEY (topic_id, topic_section_id);

ALTER TABLE ONLY public.topic_section_request
    ADD CONSTRAINT topic_section_request_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.topic_subscription
    ADD CONSTRAINT topic_subscription_pkey PRIMARY KEY (user_id, topic_id);

ALTER TABLE ONLY public.topic_upvote
    ADD CONSTRAINT topic_upvote_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.topic_view_daily
    ADD CONSTRAINT topic_view_daily_pkey PRIMARY KEY (entity_id, day);

ALTER TABLE ONLY public.trust_disposition_applied
    ADD CONSTRAINT trust_disposition_applied_pkey PRIMARY KEY (disposition_id);

ALTER TABLE ONLY public.update_log
    ADD CONSTRAINT update_log_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.galgame_post_like
    ADD CONSTRAINT uq_galgame_post_like UNIQUE (post_id, user_id);

ALTER TABLE ONLY public.topic_lottery_entry
    ADD CONSTRAINT uq_topic_lottery_entry UNIQUE (lottery_id, user_id);

ALTER TABLE ONLY public.topic_reaction
    ADD CONSTRAINT uq_topic_reaction UNIQUE (topic_id, user_id, reaction);

ALTER TABLE ONLY public.topic_reply_reaction
    ADD CONSTRAINT uq_topic_reply_reaction UNIQUE (topic_reply_id, user_id, reaction);

ALTER TABLE ONLY public.user_permission_override
    ADD CONSTRAINT user_permission_override_pkey PRIMARY KEY (user_id, permission);

ALTER TABLE ONLY public."user"
    ADD CONSTRAINT user_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.user_purge_archive
    ADD CONSTRAINT user_purge_archive_pkey PRIMARY KEY (id);

CREATE UNIQUE INDEX chat_message_read_by_chat_message_id_user_id_key ON public.chat_message_read_by USING btree (chat_message_id, user_id);

CREATE UNIQUE INDEX chat_room_name_key ON public.chat_room USING btree (name);

CREATE UNIQUE INDEX chat_room_participant_chat_room_id_user_id_key ON public.chat_room_participant USING btree (chat_room_id, user_id);

CREATE INDEX config_secret_audit_created_idx ON public.config_secret_audit USING btree (created DESC, id DESC);

CREATE UNIQUE INDEX doc_article_path_key ON public.doc_article USING btree (path);

CREATE UNIQUE INDEX doc_article_slug_key ON public.doc_article USING btree (slug);

CREATE UNIQUE INDEX doc_category_slug_key ON public.doc_category USING btree (slug);

CREATE UNIQUE INDEX galgame_like_galgame_id_user_id_key ON public.galgame_like USING btree (work_id, user_id);

CREATE UNIQUE INDEX galgame_quiz_favorite_id_key ON public.galgame_quiz_favorite USING btree (id);

CREATE INDEX galgame_rating_galgame_id_idx ON public.galgame_rating USING btree (work_id);

CREATE UNIQUE INDEX galgame_rating_like_galgame_rating_id_user_id_key ON public.galgame_rating_like USING btree (galgame_rating_id, user_id);

CREATE INDEX galgame_rating_overall_idx ON public.galgame_rating USING btree (overall);

CREATE UNIQUE INDEX galgame_rating_user_id_galgame_id_key ON public.galgame_rating USING btree (user_id, work_id);

CREATE UNIQUE INDEX galgame_resource_like_galgame_resource_id_user_id_key ON public.galgame_resource_like USING btree (galgame_resource_id, user_id);

CREATE UNIQUE INDEX galgame_resource_link_galgame_resource_id_url_key ON public.galgame_resource_link USING btree (galgame_resource_id, url);

CREATE UNIQUE INDEX galgame_toolset_alias_toolset_id_name_key ON public.galgame_toolset_alias USING btree (toolset_id, name);

CREATE UNIQUE INDEX galgame_toolset_contributor_toolset_id_user_id_key ON public.galgame_toolset_contributor USING btree (toolset_id, user_id);

CREATE UNIQUE INDEX galgame_toolset_practicality_toolset_id_user_id_key ON public.galgame_toolset_practicality USING btree (toolset_id, user_id);

CREATE UNIQUE INDEX galgame_toolset_resource_toolset_id_content_key ON public.galgame_toolset_resource USING btree (toolset_id, content) WHERE ((content)::text <> ''::text);

CREATE UNIQUE INDEX galgame_website_category_name_key ON public.galgame_website_category USING btree (name);

CREATE UNIQUE INDEX galgame_website_name_key ON public.galgame_website USING btree (name);

CREATE UNIQUE INDEX galgame_website_tag_name_key ON public.galgame_website_tag USING btree (name);

CREATE UNIQUE INDEX galgame_website_url_key ON public.galgame_website USING btree (url);

CREATE INDEX idx_activity_push_queue_enqueued ON public.activity_push_queue USING btree (enqueued);

CREATE INDEX idx_anchor_presentation_queue_enqueued ON public.anchor_presentation_queue USING btree (enqueued);

CREATE INDEX idx_annual_recap_ranking ON public.annual_recap USING btree (year, galgame_index DESC, user_id);

CREATE INDEX idx_chat_message_room_id ON public.chat_message USING btree (chat_room_id, id DESC);

CREATE INDEX idx_chat_room_participant_user ON public.chat_room_participant USING btree (user_id, chat_room_id);

CREATE INDEX idx_doc_article_sort_order ON public.doc_article USING btree (sort_order, id);

CREATE INDEX idx_feed_activity_keyset ON public.feed_activity USING btree (created DESC, type DESC, source_id DESC);

CREATE INDEX idx_feed_activity_type_keyset ON public.feed_activity USING btree (type, created DESC, source_id DESC);

CREATE INDEX idx_feed_activity_user_keyset ON public.feed_activity USING btree (user_id, created DESC, type DESC, source_id DESC);

CREATE INDEX idx_friend_link_category_order ON public.friend_link USING btree (category, sort_order);

CREATE INDEX idx_galgame_activity_created ON public.galgame_activity USING btree (created DESC);

CREATE UNIQUE INDEX idx_galgame_collection_catalog_folder ON public.galgame_collection USING btree (catalog_folder_id) WHERE (catalog_folder_id IS NOT NULL);

CREATE INDEX idx_galgame_collection_user ON public.galgame_collection USING btree (user_id, updated DESC);

CREATE INDEX idx_galgame_contributor_galgame ON public.galgame_contributor USING btree (work_id);

CREATE INDEX idx_galgame_contributor_user ON public.galgame_contributor USING btree (user_id);

CREATE INDEX idx_galgame_created ON public.galgame USING btree (created DESC);

CREATE INDEX idx_galgame_creator_created ON public.galgame USING btree (creator_user_id, created DESC);

CREATE INDEX idx_galgame_merge_discarded_old ON public.galgame_merge_discarded USING btree (old_work_id);

CREATE INDEX idx_galgame_merge_fold_active_new ON public.galgame_merge_fold USING btree (new_work_id) WHERE (undone_at IS NULL);

CREATE INDEX idx_galgame_merge_fold_active_old ON public.galgame_merge_fold USING btree (old_work_id) WHERE (undone_at IS NULL);

CREATE INDEX idx_galgame_merge_fold_row_fold ON public.galgame_merge_fold_row USING btree (fold_id);

CREATE INDEX idx_galgame_post_like_post ON public.galgame_post_like USING btree (post_id);

CREATE INDEX idx_galgame_quiz_answer_quiz_created_id ON public.galgame_quiz_answer USING btree (quiz_id, created DESC, id DESC) WHERE ((role)::text = 'answerer'::text);

CREATE INDEX idx_galgame_quiz_created ON public.galgame_quiz USING btree (created DESC);

CREATE INDEX idx_galgame_quiz_status_update_time ON public.galgame_quiz USING btree (status_update_time DESC, id DESC);

CREATE INDEX idx_galgame_quiz_user ON public.galgame_quiz USING btree (user_id);

CREATE INDEX idx_galgame_quiz_view_daily_day ON public.galgame_quiz_view_daily USING btree (day);

CREATE INDEX idx_galgame_rating_created ON public.galgame_rating USING btree (created DESC);

CREATE INDEX idx_galgame_rating_held_merged ON public.galgame_rating_held USING btree (held_at) WHERE (reason = 'merged'::text);

CREATE INDEX idx_galgame_release_date ON public.galgame USING btree (release_date);

CREATE INDEX idx_galgame_release_unsynced ON public.galgame USING btree (id) WHERE (release_date_synced_at IS NULL);

CREATE INDEX idx_galgame_renumber_2026_new ON public.galgame_renumber_2026 USING btree (new_id);

CREATE INDEX idx_galgame_resource_created ON public.galgame_resource USING btree (created DESC);

CREATE INDEX idx_galgame_resource_created_id ON public.galgame_resource USING btree (created DESC, id DESC);

CREATE INDEX idx_galgame_resource_deletion_created ON public.galgame_resource_deletion USING btree (created_at DESC, id DESC);

CREATE INDEX idx_galgame_resource_deletion_uploader ON public.galgame_resource_deletion USING btree (uploader_id, created_at DESC);

CREATE INDEX idx_galgame_resource_deletion_work ON public.galgame_resource_deletion USING btree (work_id, created_at DESC);

CREATE INDEX idx_galgame_resource_galgame_id ON public.galgame_resource USING btree (work_id);

CREATE INDEX idx_galgame_resource_platforms ON public.galgame_resource USING gin (platforms jsonb_path_ops);

CREATE INDEX idx_galgame_resource_relocation_work ON public.galgame_resource_relocation USING btree (work_id);

CREATE INDEX idx_galgame_resource_runtimes ON public.galgame_resource USING gin (runtimes jsonb_path_ops);

CREATE INDEX idx_galgame_resource_update_time ON public.galgame USING btree (resource_update_time DESC);

CREATE INDEX idx_galgame_resource_user_created ON public.galgame_resource USING btree (user_id, created DESC);

CREATE INDEX idx_galgame_toolset_created ON public.galgame_toolset USING btree (created DESC);

CREATE INDEX idx_galgame_toolset_favorite_user_created ON public.galgame_toolset_favorite USING btree (user_id, created DESC, id DESC);

CREATE INDEX idx_galgame_toolset_resource_created ON public.galgame_toolset_resource USING btree (created DESC);

CREATE INDEX idx_galgame_view_daily_day ON public.galgame_view_daily USING btree (day);

CREATE INDEX idx_galgame_website_created ON public.galgame_website USING btree (created DESC);

CREATE INDEX idx_galgame_website_status ON public.galgame_website USING btree (status);

CREATE INDEX idx_galgame_website_tag_group_id ON public.galgame_website_tag USING btree (group_id);

CREATE INDEX idx_gqa_quiz ON public.galgame_quiz_answer USING btree (quiz_id);

CREATE INDEX idx_gqa_user ON public.galgame_quiz_answer USING btree (user_id, created DESC);

CREATE INDEX idx_gqf_user ON public.galgame_quiz_favorite USING btree (user_id);

CREATE INDEX idx_gqg_galgame ON public.galgame_quiz_galgame USING btree (work_id);

CREATE INDEX idx_message_receiver_created_id ON public.message USING btree (receiver_id, created DESC, id DESC);

CREATE INDEX idx_message_root ON public.message USING btree (root_kind, root_id);

CREATE INDEX idx_message_subject ON public.message USING btree (subject_kind, subject_id);

CREATE INDEX idx_message_type_created ON public.message USING btree (type, created DESC);

CREATE INDEX idx_permission_audit_log_created ON public.permission_audit_log USING btree (created_at DESC);

CREATE INDEX idx_todo_created ON public.todo USING btree (created DESC);

CREATE UNIQUE INDEX idx_toolset_resource_artifact_uuid ON public.galgame_toolset_resource USING btree (artifact_uuid) WHERE ((artifact_uuid)::text <> ''::text);

CREATE INDEX idx_toolset_upload_toolset_id ON public.toolset_upload USING btree (toolset_id);

CREATE INDEX idx_toolset_upload_user_id ON public.toolset_upload USING btree (user_id);

CREATE INDEX idx_topic_access_scope_nonpublic ON public.topic USING btree (access_scope) WHERE (access_scope <> 'public'::text);

CREATE INDEX idx_topic_category_trgm ON public.topic USING gin (category public.gin_trgm_ops);

CREATE INDEX idx_topic_comment_content_trgm ON public.topic_comment USING gin (content public.gin_trgm_ops);

CREATE INDEX idx_topic_comment_created ON public.topic_comment USING btree (created DESC);

CREATE INDEX idx_topic_comment_parent ON public.topic_comment USING btree (parent_comment_id) WHERE (parent_comment_id IS NOT NULL);

CREATE INDEX idx_topic_comment_reply_created_id ON public.topic_comment USING btree (topic_reply_id, created, id) WHERE (status = 0);

CREATE INDEX idx_topic_comment_topic_created ON public.topic_comment USING btree (topic_id, created DESC);

CREATE INDEX idx_topic_comment_user_created ON public.topic_comment USING btree (user_id, created DESC);

CREATE INDEX idx_topic_content_trgm ON public.topic USING gin (content public.gin_trgm_ops);

CREATE INDEX idx_topic_created ON public.topic USING btree (created DESC);

CREATE INDEX idx_topic_draft_user_updated_id ON public.topic_draft USING btree (user_id, updated DESC, id DESC);

CREATE INDEX idx_topic_hidden_status_update ON public.topic USING btree (status_update_time DESC) WHERE (status = 1);

CREATE INDEX idx_topic_lottery_code_prize ON public.topic_lottery_code USING btree (prize_id, claimed_by);

CREATE INDEX idx_topic_lottery_due ON public.topic_lottery USING btree (status, deadline);

CREATE INDEX idx_topic_lottery_entry_claim_due ON public.topic_lottery_entry USING btree (claim_deadline) WHERE ((fulfillment = 'pending'::text) AND (claim_deadline IS NOT NULL));

CREATE INDEX idx_topic_lottery_entry_lottery_created_id ON public.topic_lottery_entry USING btree (lottery_id, created, id);

CREATE INDEX idx_topic_lottery_entry_user ON public.topic_lottery_entry USING btree (user_id);

CREATE INDEX idx_topic_lottery_entry_winner ON public.topic_lottery_entry USING btree (lottery_id, prize_id);

CREATE INDEX idx_topic_lottery_prize_lottery ON public.topic_lottery_prize USING btree (lottery_id, sort_order);

CREATE INDEX idx_topic_lottery_topic ON public.topic_lottery USING btree (topic_id);

CREATE INDEX idx_topic_poll_option_poll_position ON public.topic_poll_option USING btree (poll_id, "position", id);

CREATE INDEX idx_topic_poll_topic_created_id ON public.topic_poll USING btree (topic_id, created DESC, id DESC);

CREATE INDEX idx_topic_poll_vote_poll_created_id ON public.topic_poll_vote USING btree (poll_id, created, id);

CREATE INDEX idx_topic_reaction_topic ON public.topic_reaction USING btree (topic_id);

CREATE INDEX idx_topic_reaction_topic_created_id ON public.topic_reaction USING btree (topic_id, created DESC, id DESC);

CREATE INDEX idx_topic_reaction_user_reaction ON public.topic_reaction USING btree (user_id, reaction);

CREATE INDEX idx_topic_reply_content_trgm ON public.topic_reply USING gin (content public.gin_trgm_ops);

CREATE INDEX idx_topic_reply_created ON public.topic_reply USING btree (created DESC);

CREATE INDEX idx_topic_reply_reaction_reply ON public.topic_reply_reaction USING btree (topic_reply_id);

CREATE INDEX idx_topic_reply_reaction_reply_created_id ON public.topic_reply_reaction USING btree (topic_reply_id, created DESC, id DESC);

CREATE INDEX idx_topic_reply_reaction_user_reaction ON public.topic_reply_reaction USING btree (user_id, reaction);

CREATE INDEX idx_topic_reply_topic_created ON public.topic_reply USING btree (topic_id, created DESC);

CREATE INDEX idx_topic_reply_topic_floor ON public.topic_reply USING btree (topic_id, floor, id);

CREATE INDEX idx_topic_reply_user_created ON public.topic_reply USING btree (user_id, created DESC);

CREATE INDEX idx_topic_status_update_time ON public.topic USING btree (status_update_time DESC, id DESC);

CREATE INDEX idx_topic_subscription_activity ON public.topic_subscription USING btree (user_id, activity_at DESC, topic_id DESC) WHERE (notification_level = 'watching'::text);

CREATE INDEX idx_topic_subscription_watchers ON public.topic_subscription USING btree (topic_id) WHERE (notification_level = 'watching'::text);

CREATE INDEX idx_topic_title_trgm ON public.topic USING gin (title public.gin_trgm_ops);

CREATE INDEX idx_topic_upvote_topic_created_id ON public.topic_upvote USING btree (topic_id, created DESC, id DESC);

CREATE INDEX idx_topic_user_created ON public.topic USING btree (user_id, created DESC);

CREATE INDEX idx_topic_view_daily_day ON public.topic_view_daily USING btree (day);

CREATE INDEX idx_update_log_created ON public.update_log USING btree (created DESC);

CREATE INDEX idx_user_purge_archive_created ON public.user_purge_archive USING btree (created_at);

CREATE INDEX idx_user_purge_archive_purge ON public.user_purge_archive USING btree (purge_id);

CREATE INDEX idx_user_purge_archive_target ON public.user_purge_archive USING btree (target_user_id);

CREATE UNIQUE INDEX message_community_notification_id_key ON public.message USING btree (community_notification_id) WHERE (community_notification_id IS NOT NULL);

CREATE INDEX message_receiver_community_thread_idx ON public.message USING btree (receiver_id, community_thread_id) WHERE (community_thread_id IS NOT NULL);

CREATE UNIQUE INDEX topic_best_answer_id_key ON public.topic USING btree (best_answer_id);

CREATE INDEX topic_classification_fallback_idx ON public.topic_classification USING btree (created) WHERE (source = 'fallback'::text);

CREATE UNIQUE INDEX topic_comment_like_topic_comment_id_user_id_key ON public.topic_comment_like USING btree (topic_comment_id, user_id);

CREATE UNIQUE INDEX topic_favorite_topic_id_user_id_key ON public.topic_favorite USING btree (topic_id, user_id);

CREATE UNIQUE INDEX topic_pinned_reply_id_key ON public.topic USING btree (pinned_reply_id);

CREATE UNIQUE INDEX topic_poll_vote_poll_id_option_id_user_id_key ON public.topic_poll_vote USING btree (poll_id, option_id, user_id);

CREATE INDEX topic_poll_vote_user_id_poll_id_idx ON public.topic_poll_vote USING btree (user_id, poll_id);

CREATE UNIQUE INDEX topic_section_name_key ON public.topic_section USING btree (name);

CREATE UNIQUE INDEX topic_section_relation_one_per_topic ON public.topic_section_relation USING btree (topic_id);

CREATE UNIQUE INDEX topic_section_request_one_pending ON public.topic_section_request USING btree (topic_id) WHERE (state = 'pending'::text);

CREATE INDEX topic_section_request_state_idx ON public.topic_section_request USING btree (state, created DESC);

CREATE UNIQUE INDEX uniq_galgame_activity_edit_revision_id ON public.galgame_activity USING btree (edit_revision_id);

CREATE UNIQUE INDEX uniq_galgame_contributor ON public.galgame_contributor USING btree (work_id, user_id);

CREATE UNIQUE INDEX uq_topic_reply_topic_floor ON public.topic_reply USING btree (topic_id, floor);

CREATE UNIQUE INDEX ux_galgame_collection_default ON public.galgame_collection USING btree (user_id) WHERE is_default;

CREATE TRIGGER trg_activity_push_enqueue AFTER INSERT OR DELETE OR UPDATE ON public.feed_activity FOR EACH ROW EXECUTE FUNCTION public.activity_push_enqueue();

CREATE TRIGGER trg_anchor_presentation_feed_activity AFTER INSERT ON public.feed_activity FOR EACH ROW EXECUTE FUNCTION public.anchor_presentation_on_feed_activity();

CREATE TRIGGER trg_anchor_presentation_galgame AFTER INSERT OR DELETE OR UPDATE OF id, published, content_limit, catalog_rendered ON public.galgame FOR EACH ROW EXECUTE FUNCTION public.anchor_presentation_on_galgame();

CREATE TRIGGER trg_anchor_presentation_galgame_quiz AFTER INSERT OR DELETE OR UPDATE OF id, question, hide_galgame, user_id ON public.galgame_quiz FOR EACH ROW EXECUTE FUNCTION public.anchor_presentation_on_galgame_quiz();

CREATE TRIGGER trg_anchor_presentation_galgame_quiz_galgame AFTER INSERT OR DELETE OR UPDATE ON public.galgame_quiz_galgame FOR EACH ROW EXECUTE FUNCTION public.anchor_presentation_on_galgame_quiz_galgame();

CREATE TRIGGER trg_anchor_presentation_galgame_rating AFTER INSERT OR DELETE OR UPDATE OF id, work_id, user_id ON public.galgame_rating FOR EACH ROW EXECUTE FUNCTION public.anchor_presentation_on_galgame_rating();

CREATE TRIGGER trg_anchor_presentation_galgame_resource AFTER INSERT OR DELETE OR UPDATE OF id, work_id, user_id ON public.galgame_resource FOR EACH ROW EXECUTE FUNCTION public.anchor_presentation_on_galgame_resource();

CREATE TRIGGER trg_anchor_presentation_galgame_toolset AFTER INSERT OR DELETE OR UPDATE OF id, name, status, user_id ON public.galgame_toolset FOR EACH ROW EXECUTE FUNCTION public.anchor_presentation_on_galgame_toolset();

CREATE TRIGGER trg_anchor_presentation_galgame_website AFTER INSERT OR DELETE OR UPDATE OF id, name, url, age_limit ON public.galgame_website FOR EACH ROW EXECUTE FUNCTION public.anchor_presentation_on_galgame_website();

CREATE TRIGGER trg_feed_galgame AFTER INSERT OR DELETE OR UPDATE OF published, creator_user_id, created ON public.galgame FOR EACH ROW EXECUTE FUNCTION public.feed_sync_galgame();

CREATE TRIGGER trg_feed_galgame_activity AFTER INSERT OR DELETE OR UPDATE OF type, user_id, work_id, created ON public.galgame_activity FOR EACH ROW EXECUTE FUNCTION public.feed_sync_galgame_activity();

CREATE TRIGGER trg_feed_galgame_like AFTER INSERT OR DELETE OR UPDATE OF work_id, user_id, created ON public.galgame_like FOR EACH ROW EXECUTE FUNCTION public.feed_sync_galgame_like();

CREATE TRIGGER trg_feed_galgame_quiz AFTER INSERT OR DELETE OR UPDATE OF question, user_id, created ON public.galgame_quiz FOR EACH ROW EXECUTE FUNCTION public.feed_sync_galgame_quiz();

CREATE TRIGGER trg_feed_galgame_rating AFTER INSERT OR DELETE OR UPDATE OF user_id, work_id, short_summary, spoiler_level, created, written_here ON public.galgame_rating FOR EACH ROW EXECUTE FUNCTION public.feed_sync_galgame_rating();

CREATE TRIGGER trg_feed_galgame_rating_like AFTER INSERT OR DELETE OR UPDATE OF galgame_rating_id, user_id, created ON public.galgame_rating_like FOR EACH ROW EXECUTE FUNCTION public.feed_sync_galgame_rating_like();

CREATE TRIGGER trg_feed_galgame_resource AFTER INSERT OR DELETE OR UPDATE OF user_id, work_id, created ON public.galgame_resource FOR EACH ROW EXECUTE FUNCTION public.feed_sync_galgame_resource();

CREATE TRIGGER trg_feed_galgame_resource_like AFTER INSERT OR DELETE OR UPDATE OF galgame_resource_id, user_id, created ON public.galgame_resource_like FOR EACH ROW EXECUTE FUNCTION public.feed_sync_galgame_resource_like();

CREATE TRIGGER trg_feed_galgame_toolset AFTER INSERT OR DELETE OR UPDATE OF name, user_id, status, created ON public.galgame_toolset FOR EACH ROW EXECUTE FUNCTION public.feed_sync_galgame_toolset();

CREATE TRIGGER trg_feed_galgame_toolset_resource AFTER INSERT OR DELETE OR UPDATE OF note, content, user_id, toolset_id, created ON public.galgame_toolset_resource FOR EACH ROW EXECUTE FUNCTION public.feed_sync_galgame_toolset_resource();

CREATE TRIGGER trg_feed_galgame_website AFTER INSERT OR DELETE OR UPDATE OF name, url, age_limit, user_id, created ON public.galgame_website FOR EACH ROW EXECUTE FUNCTION public.feed_sync_galgame_website();

CREATE TRIGGER trg_feed_message AFTER INSERT OR DELETE OR UPDATE OF type, link, sender_id, content, created ON public.message FOR EACH ROW EXECUTE FUNCTION public.feed_sync_message();

CREATE TRIGGER trg_feed_todo AFTER INSERT OR DELETE OR UPDATE OF user_id, content, created ON public.todo FOR EACH ROW EXECUTE FUNCTION public.feed_sync_todo();

CREATE TRIGGER trg_feed_topic AFTER INSERT OR DELETE OR UPDATE OF title, content, cover_images, status, access_scope, is_nsfw, user_id, created ON public.topic FOR EACH ROW EXECUTE FUNCTION public.feed_sync_topic();

CREATE TRIGGER trg_feed_topic_comment AFTER INSERT OR DELETE OR UPDATE OF status, topic_id, user_id, content, created ON public.topic_comment FOR EACH ROW EXECUTE FUNCTION public.feed_sync_topic_comment();

CREATE TRIGGER trg_feed_topic_comment_like AFTER INSERT OR DELETE OR UPDATE OF topic_comment_id, user_id, created ON public.topic_comment_like FOR EACH ROW EXECUTE FUNCTION public.feed_sync_topic_comment_like();

CREATE TRIGGER trg_feed_topic_comment_likes AFTER UPDATE OF status ON public.topic_comment FOR EACH ROW WHEN ((old.status IS DISTINCT FROM new.status)) EXECUTE FUNCTION public.feed_sync_topic_comment_likes();

CREATE TRIGGER trg_feed_topic_favorite AFTER INSERT OR DELETE OR UPDATE OF topic_id, user_id, created ON public.topic_favorite FOR EACH ROW EXECUTE FUNCTION public.feed_sync_topic_favorite();

CREATE TRIGGER trg_feed_topic_likes AFTER UPDATE OF status, access_scope, is_nsfw ON public.topic FOR EACH ROW WHEN (((old.status IS DISTINCT FROM new.status) OR (old.access_scope IS DISTINCT FROM new.access_scope) OR (old.is_nsfw IS DISTINCT FROM new.is_nsfw))) EXECUTE FUNCTION public.feed_sync_topic_likes();

CREATE TRIGGER trg_feed_topic_reaction AFTER INSERT OR DELETE OR UPDATE OF topic_id, user_id, reaction, created ON public.topic_reaction FOR EACH ROW EXECUTE FUNCTION public.feed_sync_topic_reaction();

CREATE TRIGGER trg_feed_topic_reply AFTER INSERT OR DELETE OR UPDATE OF status, topic_id, user_id, content, created ON public.topic_reply FOR EACH ROW EXECUTE FUNCTION public.feed_sync_topic_reply();

CREATE TRIGGER trg_feed_topic_reply_likes AFTER UPDATE OF status ON public.topic_reply FOR EACH ROW WHEN ((old.status IS DISTINCT FROM new.status)) EXECUTE FUNCTION public.feed_sync_topic_reply_likes();

CREATE TRIGGER trg_feed_topic_reply_reaction AFTER INSERT OR DELETE OR UPDATE OF topic_reply_id, user_id, reaction, created ON public.topic_reply_reaction FOR EACH ROW EXECUTE FUNCTION public.feed_sync_topic_reply_reaction();

CREATE TRIGGER trg_feed_topic_upvote AFTER INSERT OR DELETE OR UPDATE OF topic_id, user_id, description, created ON public.topic_upvote FOR EACH ROW EXECUTE FUNCTION public.feed_sync_topic_upvote();

CREATE TRIGGER trg_feed_update_log AFTER INSERT OR DELETE OR UPDATE OF user_id, content, created ON public.update_log FOR EACH ROW EXECUTE FUNCTION public.feed_sync_update_log();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.activity_push_queue FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.activity_push_sent FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.anchor_presentation_queue FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.anchor_presentation_sent FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.annual_recap FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.annual_recap_site FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.chat_message FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.chat_message_read_by FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.chat_room FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.chat_room_participant FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.config_secret FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.config_secret_audit FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.dlsite_store_link FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.doc_article FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.doc_category FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.feed_activity FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.friend_link FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_activity FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_collection FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_collection_view FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_comment_community_map FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_contributor FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_like FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_merge_discarded FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_merge_fold FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_merge_fold_row FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_post_like FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_quiz FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_quiz_answer FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_quiz_favorite FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_quiz_galgame FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_quiz_view_daily FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_rating FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_rating_gone_retry FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_rating_held FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_rating_like FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_renumber_2026 FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_resource FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_resource_deletion FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_resource_like FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_resource_link FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_resource_relocation FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_toolset FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_toolset_alias FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_toolset_contributor FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_toolset_favorite FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_toolset_practicality FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_toolset_resource FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_view_daily FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_website FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_website_category FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_website_favorite FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_website_like FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_website_tag FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_website_tag_group FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.galgame_website_tag_relation FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.kungal_user_state FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.message FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.permission_audit_log FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.resource_comment_community_map FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.role_permission_override FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.site_setting FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.todo FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.toolset_upload FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_access_grant FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_classification FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_comment FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_comment_like FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_draft FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_favorite FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_lottery FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_lottery_code FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_lottery_entry FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_lottery_prize FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_poll FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_poll_option FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_poll_vote FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_reaction FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_reply FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_reply_reaction FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_section FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_section_group FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_section_legacy_relation FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_section_relation FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_section_request FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_subscription FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_upvote FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.topic_view_daily FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.trust_disposition_applied FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.update_log FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public."user" FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

CREATE TRIGGER trg_user_purge_archive AFTER INSERT OR DELETE OR UPDATE ON public.user_permission_override FOR EACH ROW WHEN ((COALESCE(current_setting('kungal.purge_id'::text, true), ''::text) <> ''::text)) EXECUTE FUNCTION public.user_purge_capture();

ALTER TABLE ONLY public.chat_message
    ADD CONSTRAINT chat_message_chat_room_id_fkey FOREIGN KEY (chat_room_id) REFERENCES public.chat_room(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.chat_message_read_by
    ADD CONSTRAINT chat_message_read_by_chat_message_id_fkey FOREIGN KEY (chat_message_id) REFERENCES public.chat_message(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.chat_room_participant
    ADD CONSTRAINT chat_room_participant_chat_room_id_fkey FOREIGN KEY (chat_room_id) REFERENCES public.chat_room(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.doc_article
    ADD CONSTRAINT doc_article_category_id_fkey FOREIGN KEY (category_id) REFERENCES public.doc_category(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_comment
    ADD CONSTRAINT fk_topic_comment_parent FOREIGN KEY (parent_comment_id) REFERENCES public.topic_comment(id) ON DELETE SET NULL;

ALTER TABLE ONLY public.galgame_like
    ADD CONSTRAINT galgame_like_galgame_id_fkey FOREIGN KEY (work_id) REFERENCES public.galgame(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.galgame_merge_fold_row
    ADD CONSTRAINT galgame_merge_fold_row_fold_id_fkey FOREIGN KEY (fold_id) REFERENCES public.galgame_merge_fold(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.galgame_quiz_answer
    ADD CONSTRAINT galgame_quiz_answer_quiz_id_fkey FOREIGN KEY (quiz_id) REFERENCES public.galgame_quiz(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.galgame_quiz_favorite
    ADD CONSTRAINT galgame_quiz_favorite_quiz_id_fkey FOREIGN KEY (quiz_id) REFERENCES public.galgame_quiz(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.galgame_quiz_galgame
    ADD CONSTRAINT galgame_quiz_galgame_quiz_id_fkey FOREIGN KEY (quiz_id) REFERENCES public.galgame_quiz(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.galgame_rating_like
    ADD CONSTRAINT galgame_rating_like_galgame_rating_id_fkey FOREIGN KEY (galgame_rating_id) REFERENCES public.galgame_rating(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.galgame_resource
    ADD CONSTRAINT galgame_resource_galgame_id_fkey FOREIGN KEY (work_id) REFERENCES public.galgame(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.galgame_resource_like
    ADD CONSTRAINT galgame_resource_like_galgame_resource_id_fkey FOREIGN KEY (galgame_resource_id) REFERENCES public.galgame_resource(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.galgame_resource_link
    ADD CONSTRAINT galgame_resource_link_galgame_resource_id_fkey FOREIGN KEY (galgame_resource_id) REFERENCES public.galgame_resource(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.galgame_toolset_alias
    ADD CONSTRAINT galgame_toolset_alias_toolset_id_fkey FOREIGN KEY (toolset_id) REFERENCES public.galgame_toolset(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.galgame_toolset_contributor
    ADD CONSTRAINT galgame_toolset_contributor_toolset_id_fkey FOREIGN KEY (toolset_id) REFERENCES public.galgame_toolset(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.galgame_toolset_favorite
    ADD CONSTRAINT galgame_toolset_favorite_toolset_id_fkey FOREIGN KEY (toolset_id) REFERENCES public.galgame_toolset(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.galgame_toolset_practicality
    ADD CONSTRAINT galgame_toolset_practicality_toolset_id_fkey FOREIGN KEY (toolset_id) REFERENCES public.galgame_toolset(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.galgame_toolset_resource
    ADD CONSTRAINT galgame_toolset_resource_toolset_id_fkey FOREIGN KEY (toolset_id) REFERENCES public.galgame_toolset(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.galgame_website
    ADD CONSTRAINT galgame_website_category_id_fkey FOREIGN KEY (category_id) REFERENCES public.galgame_website_category(id) ON UPDATE CASCADE ON DELETE RESTRICT;

ALTER TABLE ONLY public.galgame_website_favorite
    ADD CONSTRAINT galgame_website_favorite_website_id_fkey FOREIGN KEY (website_id) REFERENCES public.galgame_website(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.galgame_website_like
    ADD CONSTRAINT galgame_website_like_website_id_fkey FOREIGN KEY (website_id) REFERENCES public.galgame_website(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.galgame_website_tag
    ADD CONSTRAINT galgame_website_tag_group_id_fkey FOREIGN KEY (group_id) REFERENCES public.galgame_website_tag_group(id) ON UPDATE CASCADE ON DELETE SET NULL;

ALTER TABLE ONLY public.galgame_website_tag_relation
    ADD CONSTRAINT galgame_website_tag_relation_galgame_website_id_fkey FOREIGN KEY (galgame_website_id) REFERENCES public.galgame_website(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.galgame_website_tag_relation
    ADD CONSTRAINT galgame_website_tag_relation_galgame_website_tag_id_fkey FOREIGN KEY (galgame_website_tag_id) REFERENCES public.galgame_website_tag(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.toolset_upload
    ADD CONSTRAINT toolset_upload_toolset_id_fkey FOREIGN KEY (toolset_id) REFERENCES public.galgame_toolset(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_access_grant
    ADD CONSTRAINT topic_access_grant_topic_id_fkey FOREIGN KEY (topic_id) REFERENCES public.topic(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.topic
    ADD CONSTRAINT topic_best_answer_id_fkey FOREIGN KEY (best_answer_id) REFERENCES public.topic_reply(id) ON DELETE SET NULL;

ALTER TABLE ONLY public.topic_classification
    ADD CONSTRAINT topic_classification_topic_id_fkey FOREIGN KEY (topic_id) REFERENCES public.topic(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_comment_like
    ADD CONSTRAINT topic_comment_like_topic_comment_id_fkey FOREIGN KEY (topic_comment_id) REFERENCES public.topic_comment(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_comment
    ADD CONSTRAINT topic_comment_topic_id_fkey FOREIGN KEY (topic_id) REFERENCES public.topic(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_comment
    ADD CONSTRAINT topic_comment_topic_reply_id_fkey FOREIGN KEY (topic_reply_id) REFERENCES public.topic_reply(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_favorite
    ADD CONSTRAINT topic_favorite_topic_id_fkey FOREIGN KEY (topic_id) REFERENCES public.topic(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_lottery_code
    ADD CONSTRAINT topic_lottery_code_lottery_id_fkey FOREIGN KEY (lottery_id) REFERENCES public.topic_lottery(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_lottery_code
    ADD CONSTRAINT topic_lottery_code_prize_id_fkey FOREIGN KEY (prize_id) REFERENCES public.topic_lottery_prize(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_lottery_entry
    ADD CONSTRAINT topic_lottery_entry_lottery_id_fkey FOREIGN KEY (lottery_id) REFERENCES public.topic_lottery(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_lottery_prize
    ADD CONSTRAINT topic_lottery_prize_lottery_id_fkey FOREIGN KEY (lottery_id) REFERENCES public.topic_lottery(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_lottery
    ADD CONSTRAINT topic_lottery_topic_id_fkey FOREIGN KEY (topic_id) REFERENCES public.topic(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.topic
    ADD CONSTRAINT topic_pinned_reply_id_fkey FOREIGN KEY (pinned_reply_id) REFERENCES public.topic_reply(id) ON DELETE SET NULL;

ALTER TABLE ONLY public.topic_poll_option
    ADD CONSTRAINT topic_poll_option_poll_id_fkey FOREIGN KEY (poll_id) REFERENCES public.topic_poll(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_poll
    ADD CONSTRAINT topic_poll_topic_id_fkey FOREIGN KEY (topic_id) REFERENCES public.topic(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_poll_vote
    ADD CONSTRAINT topic_poll_vote_option_id_fkey FOREIGN KEY (option_id) REFERENCES public.topic_poll_option(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_poll_vote
    ADD CONSTRAINT topic_poll_vote_poll_id_fkey FOREIGN KEY (poll_id) REFERENCES public.topic_poll(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_reaction
    ADD CONSTRAINT topic_reaction_topic_id_fkey FOREIGN KEY (topic_id) REFERENCES public.topic(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_reply_reaction
    ADD CONSTRAINT topic_reply_reaction_topic_reply_id_fkey FOREIGN KEY (topic_reply_id) REFERENCES public.topic_reply(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_reply
    ADD CONSTRAINT topic_reply_topic_id_fkey FOREIGN KEY (topic_id) REFERENCES public.topic(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_section
    ADD CONSTRAINT topic_section_group_id_fkey FOREIGN KEY (group_id) REFERENCES public.topic_section_group(id);

ALTER TABLE ONLY public.topic_section_legacy_relation
    ADD CONSTRAINT topic_section_legacy_relation_topic_id_fkey FOREIGN KEY (topic_id) REFERENCES public.topic(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_section_relation
    ADD CONSTRAINT topic_section_relation_topic_id_fkey FOREIGN KEY (topic_id) REFERENCES public.topic(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_section_relation
    ADD CONSTRAINT topic_section_relation_topic_section_id_fkey FOREIGN KEY (topic_section_id) REFERENCES public.topic_section(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_section_request
    ADD CONSTRAINT topic_section_request_topic_id_fkey FOREIGN KEY (topic_id) REFERENCES public.topic(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_subscription
    ADD CONSTRAINT topic_subscription_topic_id_fkey FOREIGN KEY (topic_id) REFERENCES public.topic(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.topic_upvote
    ADD CONSTRAINT topic_upvote_topic_id_fkey FOREIGN KEY (topic_id) REFERENCES public.topic(id) ON UPDATE CASCADE ON DELETE CASCADE;

INSERT INTO public.doc_category VALUES
	(1, 'galgame', 'Galgame', '', '', 0, '2026-12-28 20:24:50.765-08', '2026-12-28 20:24:50.765-08'),
	(2, 'notice', '网站公告', '', '', 1, '2026-12-28 20:24:50.765-08', '2026-12-28 20:24:50.765-08'),
	(3, 'kun', '关于鲲', '', '', 2, '2026-12-28 20:24:50.765-08', '2026-12-28 20:24:50.765-08'),
	(4, 'other', '其它', '', '', 3, '2026-12-28 20:24:50.765-08', '2026-12-28 20:24:50.765-08');

INSERT INTO public.friend_link VALUES
	(1, 'official', '鲲 Galgame 论坛（备用网址）', 'https://www.kungal.org', '世界上最萌的 Galgame 论坛! 现阶段世界上最先进的 Galgame 资源发布网站! 永远免费! Galgame 下载, Galgame 资源网站', '/friends/kunForum.webp', 'normal', 0, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(2, 'official', '鲲 Galgame 补丁', 'https://www.moyu.moe', '开源, 免费, 零门槛, 纯手写, 最先进的 Galgame 补丁资源下载站, 提供 Windows, 安卓, KRKR, Tyranor 等各类平台的 Galgame 补丁资源下载。永远免费！', '/friends/kunPatch.webp', 'normal', 1, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(3, 'official', '鲲 Galgame 表情包', 'https://sticker.kungal.com/', 'Galgame 表情包网站, 鲲 Galgame, Galgame 表情包下载, Galgame, 表情包, 下载', '/friends/kunSticker.webp', 'normal', 2, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(4, 'official', '鲲 Galgame 导航', 'https://nav.kungal.org/', '鲲 Galgame 导航页, 指明鲲 Galgame 网站集群的所有网站', '/friends/kunNav.webp', 'normal', 3, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(5, 'galgame', 'ACGNGAME', 'https://acgn.games', 'ACGNGAME, Gal World, Galgame 游戏爱好者之家', '/friends/acgngame.webp', 'normal', 0, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(6, 'galgame', '失落的小站', 'https://shinnku.com', 'Upset Gal, 失落的小站 失落小站 - galgame资源站', '/friends/shinnku.webp', 'normal', 1, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(7, 'galgame', '月幕 galgame', 'https://www.ymgal.games', 'YM Galgame, 月幕 Galgame -最戳你XP的美少女游戏综合交流平台 | 来感受这绝妙的艺术体裁', '/friends/ymgal.webp', 'normal', 2, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(8, 'galgame', 'Galgamer', 'https://galgamer.moe', '因爲你是一個一個一個 <Galgamer/美少女> 啊啊啊啊阿', '/friends/galgamer.webp', 'normal', 3, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(9, 'galgame', 'Hikarinagi', 'https://www.hikarinagi.org/', 'Hikarinagi致力于为所有ACG爱好者提供一个交流和分享的平台! 你不仅可以找到汉化Galgame、小说、漫画等等超多资源, 还能和谐愉快地与大家互动!', '/friends/hikarinagi.webp', 'normal', 4, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(10, 'galgame', '青桔网', 'https://www.qingju.org/', '青桔网是由青桔移植组建立的非盈利型galgame免费分享平台', '/friends/qingju.webp', 'normal', 5, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(11, 'galgame', 'TouchGal', 'https://www.touchgal.us/', 'TouchGAL是立足于分享快乐的一站式Galgame文化社区, 为Gal爱好者提供一片净土!', '/friends/touchgal.webp', 'normal', 6, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(12, 'galgame', '维咔 ACG', 'https://www.vikacg.com/', '维咔VikACG[V站] - 肥宅们的欢乐家园', '/friends/vikacg.webp', 'normal', 7, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(13, 'galgame', '紫缘社', 'https://galzy.eu.org/', 'Galgame 资源站, 这里收录了大部分电脑端与手机端的汉化 Galgame', '/friends/galzy.webp', 'normal', 8, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(14, 'galgame', 'Singureo', 'https://www.singureo.com/', '本站自2025年1月25日正式上线以来,始终以简洁美观人性化的理念运营,以用户的体验为主,希望能够给广大用户带来优质的体验', '/friends/singureo.webp', 'normal', 9, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(15, 'galgame', '梓澪の妙妙屋', 'https://zi0.cc/', '梓澪のGalgame仓库', '/friends/zi0.webp', 'normal', 10, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(16, 'galgame', '绮梦 ACG', 'https://acgs.one/', '专注分享次元世界 - Galgame, 游戏, 免费, 下载', '/friends/acgs.webp', 'normal', 11, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(17, 'galgame', '喵源领域', 'https://www.nekotaku.me/', '喵源领域是一个专注于高质量的Galgame文化分享网站, 提供最新最全的Galgame相关文件下载服务, 助力将Galgame游戏文化推向世界!', '/friends/nekotaku.webp', 'normal', 12, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(18, 'galgame', 'Galgame 月谣', 'https://www.sayafx.space/', 'Galgame, 月谣, 月谣分享, Galgame 月谣, Galgame 下载, 免费 Galgame, Galgame 资讯', '/friends/sayafx.webp', 'normal', 13, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(19, 'galgame', '量子 ACG', 'https://www.lzacg.top/', '量子ACG是一个以游戏为主, 进而推动日语学习的网站', '/friends/lzacg.webp', 'normal', 14, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(20, 'galgame', '御爱同萌', 'https://www.ai2.moe/', '禦愛同萌！一個以非營利為目的的交流社區', '/friends/ai2moe.webp', 'normal', 15, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(21, 'galgame', 'Galgamex', 'https://www.galgamex.net/', 'Galgamex是一个集多种功能于一体的综合性社区。在这里, 你能畅聊二次元话题, 结交志同道合的朋友, 还能获取海量二次元资源, 全部免费下载。', '/friends/galgamex.webp', 'normal', 16, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(22, 'galgame', 'Nysoure', 'https://res.nyne.dev/', 'Nysoure 是一个galgame分享网站', '/friends/nysoure.webp', 'normal', 17, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(23, 'galgame', 'LyCorisGal', 'https://www.lycorisgal.com/', 'LyCorisGal 是一个Gal引导资源站。帮助用户学习并获取资源', '/friends/lycorisgal.webp', 'normal', 18, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(24, 'galgame', 'NekoGal', 'https://www.nekogal.com/', 'NekoGAL- Galgame传递者, 免费·高质量 Galgame 资源站', '/friends/nekogal.webp', 'normal', 19, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(25, 'galgame', 'KDays', 'https://bbs2.kdays.net/', 'GalGame 动漫综合向论坛', '/friends/kdays.webp', 'normal', 20, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(26, 'galgame', '0721_Galgame', 'https://nn0721.icu/', 'Galgame,Galgame网站,Galgame下载,Galgame资源,Galgame汉化Galgame制作,Galgame讨论', '/friends/0721_galgame.webp', 'normal', 21, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(27, 'galgame', '次元宅社', 'https://www.acgsekai.xyz/', '次元宅社, 提供ACGN资源, 是公益性的全免费资源分享平台。打造二次元网站一片净土, 我们的理念是开放、共创, 希望与您共同CHANGE SEKAI!', '/friends/acgsekai.webp', 'normal', 22, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(28, 'galgame', '05的资源小站', 'https://05fx.022016.xyz/', '05号机 一手维护建设的资源站', '/friends/05.webp', 'normal', 23, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(29, 'galgame', '玖黎 ACG', 'https://feiyuwan.top/', '一个免费分享 Gal, Cos, Asmr 的网站', '/friends/feiyuwan.webp', 'normal', 24, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(30, 'galgame', '书音的图书馆', 'https://shionlib.com/zh/', '书音的图书馆 - 免费、开源、零门槛的 视觉小说 / Galgame 档案库', '/friends/shionlib.webp', 'normal', 25, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(31, 'galgame', '初音游戏库', 'https://mikugame.icu/', 'MikuGame初音游戏库是专业的游戏资源分享平台, 提供海量免费3A大作、Galgame视觉小说游戏、绅士游戏等各类游戏资源下载。', '/friends/mikugame.webp', 'normal', 26, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(32, 'galgame', '米洛次元', 'https://www.mikiacg.com/', '优质-免费-干净-简洁, 免费,优质精品游戏', '/friends/mikiacg.webp', 'normal', 27, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(33, 'galgame', 'KisuGal', 'https://kisugal.icu/', '免费的galgame资源下载平台', '/friends/kisugal.webp', 'normal', 28, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(34, 'others', 'OhMyGPT', 'https://ohmygpt.com', 'OhMyGPT.COM 可以让你便捷地无限量访问GPT-3.5-turbo、GPT-3.5-turbo-16k、GPT-4、GPT-4-32k、DALL-E、whisper、MidJourney等先进的AI模型。', '/friends/ohmygpt.webp', 'normal', 0, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(35, 'others', 'Koibumi URL Shorten', 'https://s.koid.cc/', 'A simple url shorten app', '/friends/koibumi.webp', 'normal', 1, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(36, 'others', 'TGNAV', 'https://tgnav.github.io/', 'TGNAV - Telegram频道群组导航。收录Telegram上的优质频道和群组, 打造一个高质量Telegram导航', '/friends/tgnav.webp', 'normal', 2, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(37, 'others', '梦璃', 'https://moeli-desu.com/', '梦璃, 一个 ACG 综合资源分享平台, 一处为阁下提供分享 COSAV 的净土', '/friends/moeli.webp', 'normal', 3, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(38, 'others', 'ACG 盒子', 'https://www.acgbox.link/', 'ACG 盒子, ACG 二次元导航网站, 收录 ACG 二次元相关的网站, 打造一个 ACG 二次元专属的网站。', '/friends/acgbox.webp', 'normal', 4, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(39, 'others', '初音导航', 'https://www.chooiin.com/', '最初的声音，无限的未来。', '/friends/chooiin.webp', 'normal', 5, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', ''),
	(40, 'others', '萌哩 - 萌萌的二次元美图', 'https://www.moely.link/', '全网精选二次元美图，提供高质量原图下载', '/friends/moely.webp', 'normal', 6, '2026-12-28 20:24:49.885525-08', '2026-12-28 20:24:49.885525-08', '');

INSERT INTO public.galgame_website_tag_group VALUES
	(1, 'ad', '广告程度', '', 10, false, '2026-12-28 20:24:50.234737-08', '2026-12-28 20:24:50.234737-08'),
	(2, 'open', '开源情况', '', 20, false, '2026-12-28 20:24:50.234737-08', '2026-12-28 20:24:50.234737-08'),
	(3, 'resource', '资源数量', '', 30, false, '2026-12-28 20:24:50.234737-08', '2026-12-28 20:24:50.234737-08'),
	(4, 'update', '资源更新频率', '', 40, false, '2026-12-28 20:24:50.234737-08', '2026-12-28 20:24:50.234737-08'),
	(5, 'storage', '下载方式', '', 50, false, '2026-12-28 20:24:50.234737-08', '2026-12-28 20:24:50.234737-08'),
	(6, 'support', '补档速度', '', 60, false, '2026-12-28 20:24:50.234737-08', '2026-12-28 20:24:50.234737-08'),
	(7, 'trash_storage', '网赚盘比例', '', 70, false, '2026-12-28 20:24:50.234737-08', '2026-12-28 20:24:50.234737-08'),
	(8, 'age', '网站年龄', '', 80, false, '2026-12-28 20:24:50.234737-08', '2026-12-28 20:24:50.234737-08'),
	(9, 'threshold', '访问门槛', '', 90, false, '2026-12-28 20:24:50.234737-08', '2026-12-28 20:24:50.234737-08'),
	(10, 'intro', '内容介绍', '', 100, false, '2026-12-28 20:24:50.234737-08', '2026-12-28 20:24:50.234737-08'),
	(11, 'curation', '内容筛选与整理', '', 110, false, '2026-12-28 20:24:50.234737-08', '2026-12-28 20:24:50.234737-08'),
	(12, 'mobile', '移动端适配', '', 120, false, '2026-12-28 20:24:50.234737-08', '2026-12-28 20:24:50.234737-08'),
	(13, 'search', '搜索支持', '', 130, false, '2026-12-28 20:24:50.234737-08', '2026-12-28 20:24:50.234737-08'),
	(14, 'vibe', '网站氛围', '', 140, false, '2026-12-28 20:24:50.234737-08', '2026-12-28 20:24:50.234737-08'),
	(15, 'active', '社区活跃度', '', 150, false, '2026-12-28 20:24:50.234737-08', '2026-12-28 20:24:50.234737-08'),
	(16, 'performance', '网站性能', '', 160, false, '2026-12-28 20:24:50.234737-08', '2026-12-28 20:24:50.234737-08'),
	(17, 'security', '网站安全性', '', 170, false, '2026-12-28 20:24:50.234737-08', '2026-12-28 20:24:50.234737-08'),
	(18, 'misc', '网站类型', '', 180, true, '2026-12-28 20:24:50.234737-08', '2026-12-28 20:24:50.234737-08');

INSERT INTO public.topic_section_group VALUES
	(1, 'galgame', 'Galgame', 0, 'galgame', '2026-12-28 20:24:50.786-08', '2026-12-28 20:24:50.786-08'),
	(2, 'resource', '资源', 1, 'galgame', '2026-12-28 20:24:50.786-08', '2026-12-28 20:24:50.786-08'),
	(3, 'technique', '技术', 2, 'technique', '2026-12-28 20:24:50.786-08', '2026-12-28 20:24:50.786-08'),
	(4, 'community', '综合', 3, 'others', '2026-12-28 20:24:50.786-08', '2026-12-28 20:24:50.786-08');

INSERT INTO public.topic_section VALUES
	(1, 'galgame-discussion', '2026-12-28 20:24:50.786-08', '2026-12-28 20:24:50.786-08', 1, 'Galgame 讨论', '围绕 Galgame 本身展开交流的分区。你可以在这里聊正在玩或已经通关的作品、角色与剧情、声优与画师、会社动态，也可以发起推荐、比较、吐槽与感想分享，或者询问某部作品值不值得玩。篇幅不限，但请尽量说清你想讨论的作品与话题。系统性的长篇评测请发到「长文评价」，攻略与存档请发到「Galgame 攻略」，寻找资源请发到「寻求资源」，游戏运行时遇到的问题请发到「游戏运行」。', 'lucide:messages-square', 'primary', 0, false, false, false, '', '[]'),
	(2, 'galgame-walkthrough', '2026-12-28 20:24:50.786-08', '2026-12-28 20:24:50.786-08', 1, 'Galgame 攻略', '发布与通关相关的实用内容：路线与选项攻略、全结局与全 CG 达成方法、存档分享、流程图、隐藏要素说明，以及与攻略配套的工具用法等。请在标题注明作品名，正文写清适用的版本（原版、汉化版、移植版）与语言，并标注涉及剧透的部分。转载他人的攻略请注明出处。如果只是想问某条线怎么走、某个选项怎么选，请写明你已经尝试过的步骤，单纯的提问请发到「Galgame 讨论」。', 'lucide:map', 'primary', 1, false, false, false, '', '[]'),
	(3, 'news', '2026-12-28 20:24:50.786-08', '2026-12-28 20:24:50.786-08', 1, '新作资讯', '发布 Galgame 相关的新消息：新作公布与发售日、体验版与官方情报、汉化与移植进度、会社动态、展会与活动、促销与限时免费，以及业界新闻等。请在标题写明作品或会社名称，正文附上消息来源链接，并尽量注明消息的日期；传闻与未经证实的消息请明确标注。对某条资讯的长篇看法可以发到「长文评价」，只是想聊聊某部新作请发到「Galgame 讨论」。本区不接受资源下载链接。', 'lucide:newspaper', 'primary', 3, false, false, false, '', '[]'),
	(4, 'review', '2026-12-28 20:24:50.786-08', '2026-12-28 20:24:50.786-08', 1, '长文评价', '面向有分量的长篇内容：作品评测、通关感想、剧情与人物分析、系列或会社的回顾、题材与流派的考察，以及与 Galgame 相关的考据与长篇随笔。这里看重内容的完整度与个人见解，建议有清晰的结构，并在开头注明是否包含剧透。简短的一句话感想、推荐请求或闲聊请发到「Galgame 讨论」；与 Galgame 无关的文章请发到「ACGN」或「日常杂谈」。原创文章欢迎注明作者与首发地址。', 'lucide:book-open-text', 'primary', 2, false, false, false, '', '[]'),
	(5, 'resource-seeking', '2026-12-28 20:24:50.786-08', '2026-12-28 20:24:50.786-08', 2, '寻求资源', '寻找难以获得的 Galgame 及相关资源：游戏本体、补丁、汉化、原声、画集、设定集等。发布话题会消耗 10 萌萌点，话题不会出现在主页与全部话题列表中，你可以把最有帮助的回复采纳为最佳答案。请在标题写明作品名，正文写清你需要的版本、语言与平台，以及你已经找过哪些地方。本站已有资源的作品请先到作品页查找；分享资源请到作品页发布，不要发在话题中。', 'lucide:search', 'warning', 4, false, true, true, '', '[]'),
	(6, 'resource-release', '2026-12-28 20:24:50.786-08', '2026-12-28 20:24:50.786-08', 2, '资源发布', '早期论坛里用户在话题中发布 Galgame 资源的归档分区。现在 Galgame 资源统一在作品页发布与管理，本分区已经归档，不再接受新的话题，只保留历史话题供大家查阅。如果你想分享资源，请前往对应作品的页面发布；如果找不到需要的资源，请发到「寻求资源」。历史话题中的链接可能已经失效，遇到问题欢迎在「站务相关」反馈，我们会尽量协助处理。', 'lucide:archive', 'default', 5, true, false, false, '', '[]'),
	(7, 'tech-help', '2026-12-28 20:24:50.786-08', '2026-12-28 20:24:50.786-08', 3, '技术求助', '简短的技术提问放在这里，例如「这个游戏为什么打不开」「这个报错是怎么回事」，没有附带报错信息、截图或排查过程的问题都属于本区。发布话题会消耗 10 萌萌点，话题不会出现在主页与全部话题列表中。如果你写清了运行环境、完整的报错内容或截图，以及已经尝试过的方法，你的提问对其他人同样有参考价值，会被归入「游戏运行」或「开发技术」，不消耗萌萌点。', 'lucide:life-buoy', 'warning', 6, false, true, true, '', '[]'),
	(10, 'site', '2026-12-28 20:24:50.786-08', '2026-12-28 20:24:50.807-08', 4, '站务相关', '关于本站与 KUN Galgame 旗下站点的一切：功能建议、问题与 Bug 反馈、使用疑问、规则讨论、举报与申诉、补丁站（moyu.moe）相关的反馈，以及站点公告与活动。反馈问题时请写清页面地址、你的操作步骤、设备与浏览器，以及看到的提示或截图，这能帮助我们更快定位问题。对话题的分区有异议时，请直接在话题页申请管理员调整，不需要另外发帖。', 'lucide:megaphone', 'secondary', 12, false, false, false, '', '[]'),
	(11, 'daily', '2026-12-28 20:24:50.786-08', '2026-12-28 20:24:50.807-08', 4, '日常杂谈', '与 ACGN 和技术都不直接相关的日常交流：生活记录、学习与工作、心情与随笔、兴趣爱好、有趣的见闻，以及暂时找不到合适分区的话题。可以轻松随意，但请保持友善，不要发布广告、引战或违反社区规则的内容。话题主要关于某部 Galgame 的，请发到「Galgame 讨论」；关于动画、漫画、轻小说或音乐的，请发到「ACGN」；关于本站的建议与反馈，请发到「站务相关」。', 'lucide:coffee', 'secondary', 11, false, false, false, '', '[]'),
	(12, 'acgn', '2026-12-28 20:24:50.786-08', '2026-12-28 20:24:50.807-08', 4, 'ACGN', 'Galgame 以外的二次元内容：动画、漫画、轻小说、音乐与声优、其它类型的游戏、同人与周边等。可以发布新番讨论、作品推荐与感想、追番记录、歌曲分享、活动与展会见闻等。如果内容主要围绕某部 Galgame 或其改编作品，请优先发到「Galgame 讨论」；系统性的长篇评测可以发到「长文评价」。涉及剧透请在开头注明，本区同样不接受资源下载链接，分享资源请前往作品页。', 'lucide:sparkles', 'secondary', 10, false, false, false, '', '[]'),
	(13, 'galgame-porting', '2026-12-28 20:24:50.807-08', '2026-12-28 20:24:50.807-08', 3, 'Galgame 移植', '发布 Galgame 移植版的分区：把 Galgame 移植到安卓、iOS、Mac、Linux、网页等平台，包括跨引擎移植（如移植到 Ren''Py）、原生重写、模拟器适配包与整合版等。请在标题写明作品名与目标平台，正文说明移植方式、对应的原版与汉化版本、已知问题与反馈渠道。移植后的游戏本体可以上传到友站 LetMoe·一起萌 的对应作品页，上传后鲲 Galgame 论坛的作品页会显示直链下载。寻找或请求移植版请发到「寻求资源」，运行移植版遇到的问题请发到「游戏运行」，移植技术的教程与讨论请发到「开发技术」。', 'lucide:monitor-smartphone', 'success', 8, false, false, false, '', '[]'),
	(8, 'game-running', '2026-12-28 20:24:50.786-08', '2026-12-28 20:24:50.807-08', 3, '游戏运行', '讨论让 Galgame 正常运行的一切：安装与解压、转区与乱码、字体与分辨率、补丁与汉化的使用、模拟器与移植方案（如 Winlator、KiriKiri、ONScripter）、存档迁移，以及 Linux、macOS 与手机上的运行方法。这里欢迎有价值的提问：请写清系统与设备、游戏版本、完整的报错内容或截图，以及你已经尝试过的步骤。经验分享与教程同样欢迎，发布移植版请到「Galgame 移植」。缺少这些信息的简短提问会被归入「技术求助」。', 'lucide:monitor-play', 'success', 7, false, false, false, '', '[]'),
	(9, 'development', '2026-12-28 20:24:50.786-08', '2026-12-28 20:24:50.807-08', 3, '开发技术', '与开发和技术本身相关的交流：编程语言与框架、Web 与客户端开发、游戏引擎与脚本、汉化与逆向工程、机器学习与 AI 工具、Linux 与服务器、设计与多媒体软件、实用工具与网站分享等。欢迎教程、经验总结、项目展示与有价值的技术提问；提问请写清环境、你的目标、完整的报错与已经尝试的方法。发布 Galgame 移植版请到「Galgame 移植」，只为让某个游戏跑起来的问题请发到「游戏运行」，缺少排查信息的简短提问会被归入「技术求助」。', 'lucide:code', 'success', 9, false, false, false, '', '[]');

SELECT pg_catalog.setval('public.doc_category_id_seq', 4, true);

SELECT pg_catalog.setval('public.friend_link_id_seq', 40, true);

SELECT pg_catalog.setval('public.galgame_website_tag_group_id_seq', 18, true);

SELECT pg_catalog.setval('public.topic_section_group_id_seq', 4, true);

SELECT pg_catalog.setval('public.topic_section_id_seq', 13, true);

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'the baseline is not rolled back'; END $$;
-- +goose StatementEnd
