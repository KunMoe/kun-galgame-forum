package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"kun-galgame-api/internal/infrastructure/database"

	"github.com/jackc/pgx/v5/pgconn"
)

// restoreSnapshot puts a row a fold deleted back on the old work. It was
// deleted because into, the fold's survivor, held the same user's or quiz's
// row; catalog's own undo splits a folded row back out only while the row it
// was folded into still exists, so this one does the same: someone who undid
// the survivor's copy since keeps it undone. A purged author's row stays out.
func (u *unfolder) restoreSnapshot(ctx context.Context, t mergeTable, key int64, before []byte, into int) error {
	table := t.table
	var row map[string]any
	if err := json.Unmarshal(before, &row); err != nil {
		return err
	}
	if uid, ok := row["user_id"].(float64); ok {
		purged, err := database.Value[bool](ctx, u.tx, `SELECT EXISTS (SELECT 1 FROM user_purge_archive WHERE target_user_id = $1 AND restored_at IS NULL)`,
			int(uid))
		if err != nil {
			return err
		}
		if purged {
			u.problem(table, key, UnfoldPurgedUser, nil)
			return nil
		}
	}
	if peer, ok := row[t.peer]; ok && t.peer != "" {
		chain, err := foldChain(ctx, u.tx, into)
		if err != nil {
			return err
		}
		alive, err := database.Value[bool](ctx, u.tx, fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %s WHERE work_id = ANY($1) AND %s = $2)`, table, t.peer),
			chain, peer)
		if err != nil {
			return err
		}
		if !alive {
			u.problem(table, key, UnfoldGone, nil)
			return nil
		}
	}
	row["work_id"] = u.old
	raw, err := json.Marshal(row)
	if err != nil {
		return err
	}
	n, refused, err := u.isolated(ctx, func() (int64, error) { return u.insertJSON(ctx, table, raw) })
	if err != nil {
		return err
	}
	switch {
	case refused != "":
		u.problem(table, key, refused, nil)
	case n == 0:
		u.problem(table, key, UnfoldConflict, &u.old)
	default:
		u.report.Restored += n
	}
	return nil
}

// isolated runs a write that the database may refuse (its quiz deleted since,
// a key taken) inside a savepoint and reports the refusal instead of failing:
// a refusal that repeats on every run would hold the redirect feed cursor for
// good.
func (u *unfolder) isolated(ctx context.Context, write func() (int64, error)) (int64, string, error) {
	savepoint, err := u.tx.Begin(ctx)
	if err != nil {
		return 0, "", err
	}
	n, err := write()
	if err == nil {
		return n, "", savepoint.Commit(ctx)
	}
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || (!strings.HasPrefix(pg.Code, "23") && !strings.HasPrefix(pg.Code, "22")) {
		return 0, "", err
	}
	if rb := savepoint.Rollback(ctx); rb != nil {
		return 0, "", rb
	}
	if pg.Code == "23503" {
		return 0, UnfoldGone, nil
	}
	return 0, UnfoldConflict, nil
}

// restoreOldRow puts the old work's galgame row back. A row can already be
// there: a like or a wall comment on the revived work creates a stub before
// the next sync; the snapshot then folds into it the way FoldTx folds rows,
// and the counters nothing recounts are added.
func (u *unfolder) restoreOldRow(ctx context.Context, oldRow []byte) error {
	n, err := u.insertJSON(ctx, "galgame", oldRow)
	if err != nil || n > 0 {
		return err
	}
	return execute(ctx, u.tx, `
		UPDATE galgame g SET
			view = g.view + COALESCE(o.view, 0),
			favorite_count = g.favorite_count + COALESCE(o.favorite_count, 0),
			comment_count = g.comment_count + COALESCE(o.comment_count, 0),
			published = g.published OR COALESCE(o.published, false),
			resource_publish_banned = g.resource_publish_banned OR COALESCE(o.resource_publish_banned, false),
			resource_publish_ban_reason = COALESCE(g.resource_publish_ban_reason, o.resource_publish_ban_reason),
			creator_user_id = COALESCE(g.creator_user_id, o.creator_user_id),
			created = LEAST(g.created, o.created),
			resource_update_time = GREATEST(g.resource_update_time, o.resource_update_time),
			release_date = COALESCE(g.release_date, o.release_date),
			release_date_synced_at = COALESCE(g.release_date_synced_at, o.release_date_synced_at),
			content_limit = COALESCE(g.content_limit, o.content_limit),
			original_language = COALESCE(g.original_language, o.original_language),
			catalog_checked_at = COALESCE(g.catalog_checked_at, o.catalog_checked_at)
		FROM jsonb_populate_record(NULL::galgame, $1::jsonb) o WHERE g.id = $2`, string(oldRow), u.old)
}

// The columns of the survivor's row a fold writes, compared to tell whether
// anyone has touched the row since.
const survivorColumns = `published, resource_publish_banned, resource_publish_ban_reason, creator_user_id, view, comment_count, favorite_count, created, resource_update_time`

// restoreSurvivor takes back what the fold added to the survivor's own row:
// the old work's views, and every flag the fold changed that nothing has
// changed since. A survivor row the fold created goes, but only while nothing
// references it and nobody has written to it.
func (u *unfolder) restoreSurvivor(ctx context.Context, oldRow, before, after []byte) error {
	exists, err := database.Value[bool](ctx, u.tx, `SELECT EXISTS (SELECT 1 FROM galgame WHERE id = $1)`, u.survivor)
	if err != nil {
		return err
	}
	if !exists {
		return u.restoreFoldedSurvivor(ctx, oldRow, before, after)
	}
	if before == nil && oldRow != nil {
		untouched, err := database.Value[bool](ctx, u.tx, `SELECT (`+prefixed("g", survivorColumns)+`) IS NOT DISTINCT FROM (`+prefixed("a", survivorColumns)+`)
			FROM galgame g, jsonb_populate_record(NULL::galgame, $1::jsonb) a WHERE g.id = $2`,
			sqlJSON(after), u.survivor)
		if err != nil {
			return err
		}
		referenced, err := referencedBeyondRow(ctx, u.tx, u.survivor)
		if err != nil {
			return err
		}
		if untouched && !referenced {
			delete(u.touched, u.survivor)
			return execute(ctx, u.tx, `DELETE FROM galgame WHERE id = $1`, u.survivor)
		}
		before = []byte(`{"published": false, "resource_publish_banned": false, "creator_user_id": null}`)
	}
	return execute(ctx, u.tx, `
		UPDATE galgame g SET
			view = GREATEST(g.view - COALESCE(o.view, 0), 0),
			published = CASE WHEN g.published IS NOT DISTINCT FROM a.published
				THEN COALESCE(b.published, g.published) OR EXISTS (SELECT 1 FROM galgame_resource r WHERE r.work_id = g.id)
				ELSE g.published END,
			resource_publish_banned = CASE WHEN g.resource_publish_banned IS NOT DISTINCT FROM a.resource_publish_banned
				THEN COALESCE(b.resource_publish_banned, g.resource_publish_banned) ELSE g.resource_publish_banned END,
			resource_publish_ban_reason = CASE WHEN g.resource_publish_banned IS NOT DISTINCT FROM a.resource_publish_banned
				AND g.resource_publish_ban_reason IS NOT DISTINCT FROM a.resource_publish_ban_reason
				THEN b.resource_publish_ban_reason ELSE g.resource_publish_ban_reason END,
			creator_user_id = CASE WHEN g.creator_user_id IS NOT DISTINCT FROM a.creator_user_id
				THEN b.creator_user_id ELSE g.creator_user_id END,
			created = CASE WHEN g.created IS NOT DISTINCT FROM a.created
				THEN COALESCE(b.created, g.created) ELSE g.created END,
			resource_update_time = CASE WHEN g.resource_update_time IS NOT DISTINCT FROM a.resource_update_time
				THEN COALESCE(b.resource_update_time, g.resource_update_time) ELSE g.resource_update_time END
		FROM jsonb_populate_record(NULL::galgame, $1::jsonb) a,
		     jsonb_populate_record(NULL::galgame, $2::jsonb) b,
		     jsonb_populate_record(NULL::galgame, $3::jsonb) o
		WHERE g.id = $4`, sqlJSON(after), sqlJSON(before), sqlJSON(oldRow), u.survivor)
}

// restoreFoldedSurvivor handles a survivor a later fold has merged away: the
// old work's views come off the row they ended up in, and the later fold's
// snapshot of the survivor goes back to what it was before this fold where
// nothing changed it in between. Flags the later fold ORed into its own
// survivor cannot be taken apart, so a flag this fold had changed is reported.
func (u *unfolder) restoreFoldedSurvivor(ctx context.Context, oldRow, before, after []byte) error {
	if oldRow == nil {
		return nil
	}
	at, after64 := u.survivor, u.foldID
	var first *struct {
		ID     int64
		OldRow []byte
	}
	for range 16 {
		nexts, err := database.Rows[struct {
			ID        int64
			NewWorkID int
			OldRow    []byte
		}](ctx, u.tx, `SELECT id, new_work_id, old_row FROM galgame_merge_fold
			WHERE old_work_id = $1 AND id > $2 AND undone_at IS NULL ORDER BY id LIMIT 1`, at, after64)
		if err != nil {
			return err
		}
		if len(nexts) == 0 {
			break
		}
		next := nexts[0]
		if first == nil {
			first = &struct {
				ID     int64
				OldRow []byte
			}{next.ID, next.OldRow}
		}
		if err := execute(ctx, u.tx, `UPDATE galgame_merge_fold SET old_row = jsonb_set(old_row, '{view}',
			to_jsonb(GREATEST((old_row->>'view')::int - COALESCE(($1::jsonb->>'view')::int, 0), 0)))
			WHERE id = $2 AND old_row IS NOT NULL`, string(oldRow), next.ID); err != nil {
			return err
		}
		at, after64 = next.NewWorkID, next.ID
	}
	u.touched[at] = true
	if err := execute(ctx, u.tx, `UPDATE galgame SET view = GREATEST(view - COALESCE(($1::jsonb->>'view')::int, 0), 0) WHERE id = $2`,
		string(oldRow), at); err != nil {
		return err
	}
	if first == nil || after == nil {
		return nil
	}
	flags := []string{"published", "resource_publish_banned", "creator_user_id"}
	var b, a map[string]any
	_ = json.Unmarshal(after, &a)
	if before != nil {
		_ = json.Unmarshal(before, &b)
	}
	changed := false
	for _, f := range flags {
		was := any(nil)
		if b != nil {
			was = b[f]
		} else if f != "creator_user_id" {
			was = false
		}
		if fmt.Sprint(was) != fmt.Sprint(a[f]) {
			changed = true
			if err := execute(ctx, u.tx, `UPDATE galgame_merge_fold SET old_row = jsonb_set(old_row, $1::text[], $2::jsonb)
				WHERE id = $3 AND old_row->$4 = $5::jsonb`, "{"+f+"}", jsonValue(was), first.ID, f, jsonValue(a[f])); err != nil {
				return err
			}
		}
	}
	if changed {
		u.problem("galgame", int64(u.survivor), UnfoldSurvivorFolded, &at)
	}
	return nil
}

func jsonValue(v any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}

func prefixed(alias, columns string) string {
	parts := strings.Split(columns, ", ")
	for i, c := range parts {
		parts[i] = alias + "." + c
	}
	return strings.Join(parts, ", ")
}

// sqlJSON passes a missing snapshot as SQL NULL: jsonb_populate_record refuses
// the JSON scalar null ("cannot call populate_composite on a scalar").
func sqlJSON(raw []byte) any {
	if raw == nil {
		return nil
	}
	return string(raw)
}

// insertJSON inserts a row archived with to_jsonb, naming only the columns the
// archive holds: a column added since then takes its default instead of NULL.
func (u *unfolder) insertJSON(ctx context.Context, table string, raw []byte) (int64, error) {
	var row map[string]json.RawMessage
	if err := json.Unmarshal(raw, &row); err != nil {
		return 0, err
	}
	columns, ok := u.columns[table]
	if !ok {
		var err error
		if columns, err = database.Column[string](ctx, u.tx, `SELECT column_name FROM information_schema.columns
			WHERE table_schema = current_schema() AND table_name = $1 AND is_generated = 'NEVER'`, table); err != nil {
			return 0, err
		}
		u.columns[table] = columns
	}
	keep := make([]string, 0, len(columns))
	for _, c := range columns {
		if _, ok := row[c]; ok {
			keep = append(keep, strconv.Quote(c))
		}
	}
	if len(keep) == 0 {
		return 0, errors.New("archived row names no column of " + table)
	}
	list := strings.Join(keep, ", ")
	return database.Exec(ctx, u.tx, fmt.Sprintf(`INSERT INTO %[1]s (%[2]s) SELECT %[2]s FROM jsonb_populate_record(NULL::%[1]s, $1::jsonb)
		ON CONFLICT DO NOTHING`, table, list), string(raw))
}
