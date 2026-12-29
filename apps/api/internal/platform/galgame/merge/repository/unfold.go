package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"kun-galgame-api/internal/infrastructure/database"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type MergeFold struct {
	ID        int64
	OldWorkID int
	NewWorkID int
}

const (
	UnfoldGone           = "gone"
	UnfoldElsewhere      = "elsewhere"
	UnfoldConflict       = "conflict"
	UnfoldPurgedUser     = "purged_user"
	UnfoldSurvivorFolded = "survivor_folded"
)

type UnfoldProblem struct {
	Table  string `json:"table"`
	Key    int64  `json:"key"`
	Reason string `json:"reason"`
	WorkID *int   `json:"work_id,omitempty"`
}

type UnfoldReport struct {
	FoldID    int64
	OldWorkID int
	NewWorkID int
	Restored  int64
	Problems  []UnfoldProblem
}

type foldRow struct {
	Table  string `db:"table_name"`
	Action string
	RowKey []byte
	Before []byte
}

func (r *Folds) ActiveFold(ctx context.Context, oldWorkID int) (*MergeFold, error) {
	return activeFold(ctx, r.pool, oldWorkID)
}

func activeFold(ctx context.Context, db database.Conn, oldWorkID int) (*MergeFold, error) {
	fs, err := database.Rows[MergeFold](ctx, db, `SELECT id, old_work_id, new_work_id FROM galgame_merge_fold
		WHERE old_work_id = $1 AND undone_at IS NULL ORDER BY id DESC LIMIT 1`, oldWorkID)
	if err != nil || len(fs) == 0 {
		return nil, err
	}
	f := fs[0]
	return &f, nil
}

// FoldChain is workID followed by every work it has since been folded into:
// rows a fold moved onto workID travel on with each later fold.
func (r *Folds) FoldChain(ctx context.Context, workID int) ([]int, error) {
	return foldChain(ctx, r.pool, workID)
}

func foldChain(ctx context.Context, db database.Conn, workID int) ([]int, error) {
	chain := []int{workID}
	for len(chain) < 16 {
		next, err := activeFold(ctx, db, chain[len(chain)-1])
		if err != nil {
			return nil, err
		}
		if next == nil || slices.Contains(chain, next.NewWorkID) {
			break
		}
		chain = append(chain, next.NewWorkID)
	}
	return chain, nil
}

// Unfold reverses the newest active fold of oldWorkID and returns nil when
// there is none. A work can have been folded more than once, so callers repeat
// it until it returns nil. Rows the survivor gained after the fold stay there.
//
// Each row is followed through the folds of the survivor that came after this
// one, by their ledgers: an undo that runs before theirs takes its rows back
// from wherever those folds put them and corrects their ledgers, so their own
// undo does not move the same rows a second time.
func (r *Folds) Unfold(ctx context.Context, oldWorkID int) (*UnfoldReport, error) {
	var report *UnfoldReport
	err := database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		folds, err := database.Rows[struct {
			ID             int64
			OldWorkID      int
			NewWorkID      int
			OldRow         []byte
			SurvivorBefore []byte
			SurvivorAfter  []byte
		}](ctx, tx, `SELECT id, old_work_id, new_work_id, old_row, survivor_before, survivor_after
			FROM galgame_merge_fold WHERE old_work_id = $1 AND undone_at IS NULL
			ORDER BY id DESC LIMIT 1 FOR UPDATE`, oldWorkID)
		if err != nil || len(folds) == 0 {
			return err
		}
		fold := folds[0]
		u := &unfolder{tx: tx, foldID: fold.ID, old: fold.OldWorkID, survivor: fold.NewWorkID,
			columns: map[string][]string{}, touched: map[int]bool{fold.OldWorkID: true, fold.NewWorkID: true},
			report: &UnfoldReport{FoldID: fold.ID, OldWorkID: fold.OldWorkID, NewWorkID: fold.NewWorkID}}

		if fold.OldRow != nil {
			if err := u.restoreOldRow(ctx, fold.OldRow); err != nil {
				return err
			}
		}
		rows, err := database.Rows[foldRow](ctx, tx, `SELECT table_name, action, row_key, before FROM galgame_merge_fold_row
			WHERE fold_id = $1 ORDER BY id`, fold.ID)
		if err != nil {
			return err
		}
		for _, row := range rows {
			if err := u.apply(ctx, row); err != nil {
				return fmt.Errorf("unfold %s %s: %w", row.Table, row.Action, err)
			}
		}
		if err := u.restoreSurvivor(ctx, fold.OldRow, fold.SurvivorBefore, fold.SurvivorAfter); err != nil {
			return err
		}
		for id := range u.touched {
			if err := recountAfterFold(ctx, tx, id); err != nil {
				return err
			}
		}
		problems, err := json.Marshal(u.report.Problems)
		if err != nil {
			return err
		}
		if err := execute(ctx, tx, `UPDATE galgame_merge_fold SET undone_at = $1, undo_problems = $2::jsonb WHERE id = $3`,
			time.Now(), string(problems), fold.ID); err != nil {
			return err
		}
		report = u.report
		return nil
	})
	return report, err
}

type unfolder struct {
	tx       pgx.Tx
	foldID   int64
	old      int
	survivor int
	columns  map[string][]string
	touched  map[int]bool
	report   *UnfoldReport
}

func (u *unfolder) problem(table string, key int64, reason string, workID *int) {
	u.report.Problems = append(u.report.Problems, UnfoldProblem{Table: table, Key: key, Reason: reason, WorkID: workID})
}

// laterEntry is what a later fold's ledger says about the same row.
type laterEntry struct {
	ID      int64
	FoldID  int64
	NewWork int
	Action  string
	Before  []byte
}

func (u *unfolder) later(ctx context.Context, table string, rowKey []byte, at int, after int64) (*laterEntry, error) {
	es, err := database.Rows[laterEntry](ctx, u.tx, `SELECT r.id, g.id AS fold_id, g.new_work_id AS new_work, r.action, r.before
		FROM galgame_merge_fold_row r JOIN galgame_merge_fold g ON g.id = r.fold_id
		WHERE g.undone_at IS NULL AND g.old_work_id = $1 AND g.id > $2 AND r.table_name = $3 AND r.row_key = $4::jsonb
		ORDER BY g.id LIMIT 1`, at, after, table, string(rowKey))
	if err != nil || len(es) == 0 {
		return nil, err
	}
	e := es[0]
	return &e, nil
}

// trace follows a row this fold left on the survivor through the later folds
// that moved or repointed it. It ends where the row is now, or at the later
// ledger entry that dropped it.
func (u *unfolder) trace(ctx context.Context, table string, rowKey []byte) (at int, carried []*laterEntry, dropped *laterEntry, err error) {
	at, after := u.survivor, u.foldID
	for range 16 {
		e, err := u.later(ctx, table, rowKey, at, after)
		if err != nil || e == nil {
			return at, carried, nil, err
		}
		switch e.Action {
		case "moved", "repointed":
			carried = append(carried, e)
			at, after = e.NewWork, e.FoldID
			u.touched[at] = true
		case "dropped":
			return at, carried, e, nil
		default:
			return at, carried, nil, nil
		}
	}
	return at, carried, nil, nil
}

func (u *unfolder) void(ctx context.Context, entries ...*laterEntry) error {
	ids := make([]int64, 0, len(entries))
	for _, e := range entries {
		if e != nil {
			ids = append(ids, e.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	return execute(ctx, u.tx, `DELETE FROM galgame_merge_fold_row WHERE id = ANY($1)`, ids)
}

func mergeTableOf(name string) (mergeTable, bool) {
	for _, t := range slices.Concat(mergeMovableTables, mergeUniqueTables) {
		if t.table == name {
			return t, true
		}
	}
	return mergeTable{}, false
}

func ledgerKey(raw []byte, column string) (int64, error) {
	var key map[string]json.Number
	if err := json.Unmarshal(raw, &key); err != nil {
		return 0, err
	}
	return key[column].Int64()
}

// Migration 225 dropped galgame_favorite. Folds made before it still list its
// rows, and there is no table left to put them back in.
var retiredMergeTables = map[string]bool{"galgame_favorite": true}

func (u *unfolder) apply(ctx context.Context, row foldRow) error {
	switch {
	case retiredMergeTables[row.Table]:
		return nil
	case row.Action == "moved":
		return u.moveBack(ctx, row)
	case row.Action == "dropped":
		t, ok := mergeTableOf(row.Table)
		if !ok {
			return fmt.Errorf("table %s is not folded", row.Table)
		}
		key, err := ledgerKey(row.RowKey, t.key)
		if err != nil {
			return err
		}
		return u.restoreSnapshot(ctx, t, key, row.Before, u.survivor)
	case row.Table == "galgame_contributor" && row.Action == "summed":
		return u.unsumContributor(ctx, row)
	case row.Table == "galgame_view_daily" && row.Action == "summed":
		return u.unsumViews(ctx, row)
	case row.Table == "feed_activity" && row.Action == "repointed":
		return u.repointFeed(ctx, row)
	}
	return fmt.Errorf("unknown ledger row")
}

func (u *unfolder) moveBack(ctx context.Context, row foldRow) error {
	t, ok := mergeTableOf(row.Table)
	if !ok {
		return fmt.Errorf("table %s is not folded", row.Table)
	}
	key, err := ledgerKey(row.RowKey, t.key)
	if err != nil {
		return err
	}
	at, carried, dropped, err := u.trace(ctx, t.table, row.RowKey)
	if err != nil {
		return err
	}
	if dropped != nil {
		if err := u.restoreSnapshot(ctx, t, key, dropped.Before, dropped.NewWork); err != nil {
			return err
		}
		if t.table == "galgame_contributor" {
			if err := u.unsumAbsorbedBy(ctx, dropped.FoldID, key); err != nil {
				return err
			}
		}
		return u.void(ctx, append(carried, dropped)...)
	}
	guard := ""
	if t.peer != "" {
		guard = fmt.Sprintf("AND NOT EXISTS (SELECT 1 FROM %[1]s x WHERE x.work_id = @old AND x.%[2]s = %[1]s.%[2]s)", t.table, t.peer)
	}
	moved, refused, err := u.isolated(ctx, func() (int64, error) {
		return database.Exec(ctx, u.tx, fmt.Sprintf(`UPDATE %[1]s SET work_id = @old WHERE %[2]s = @key AND work_id = @at %[3]s`,
			t.table, t.key, guard), pgx.NamedArgs{"old": u.old, "key": key, "at": at})
	})
	if err != nil {
		return err
	}
	if refused != "" {
		u.problem(t.table, key, refused, nil)
		return nil
	}
	if moved > 0 {
		u.report.Restored += moved
		return u.void(ctx, carried...)
	}
	now, err := database.Column[int](ctx, u.tx, fmt.Sprintf(`SELECT work_id FROM %s WHERE %s = $1`, t.table, t.key), key)
	if err != nil {
		return err
	}
	switch {
	case len(now) == 0:
		u.problem(t.table, key, UnfoldGone, nil)
	case slices.Contains(now, u.old):
		u.problem(t.table, key, UnfoldConflict, &u.old)
	default:
		u.problem(t.table, key, UnfoldElsewhere, &now[0])
	}
	return nil
}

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

type contributorParts struct {
	Survivor json.RawMessage `json:"survivor"`
	Absorbed json.RawMessage `json:"absorbed"`
}

const unsumContributorSQL = `
	UPDATE galgame_contributor t SET
		revision_count = GREATEST(t.revision_count - a.revision_count, 0),
		first_at = CASE WHEN t.first_at = LEAST(b.first_at, a.first_at) THEN b.first_at ELSE t.first_at END,
		last_at  = CASE WHEN t.last_at = GREATEST(b.last_at, a.last_at) THEN b.last_at ELSE t.last_at END
	FROM jsonb_populate_record(NULL::galgame_contributor, $1::jsonb) b,
	     jsonb_populate_record(NULL::galgame_contributor, $2::jsonb) a
	WHERE t.id = $3`

// unsumContributor takes this fold's absorbed revisions back off the survivor's
// contributor row. When a later fold dropped that row into another one, the
// count comes off that one instead, and the later fold's snapshots stop
// carrying it.
func (u *unfolder) unsumContributor(ctx context.Context, row foldRow) error {
	key, err := ledgerKey(row.RowKey, "id")
	if err != nil {
		return err
	}
	var parts contributorParts
	if err := json.Unmarshal(row.Before, &parts); err != nil {
		return err
	}
	_, _, dropped, err := u.trace(ctx, "galgame_contributor", row.RowKey)
	if err != nil {
		return err
	}
	target := key
	if dropped != nil {
		intos, err := database.Rows[struct {
			ID     int64
			RowKey []byte
		}](ctx, u.tx, `SELECT id, row_key FROM galgame_merge_fold_row WHERE fold_id = $1 AND action = 'summed'
			AND table_name = 'galgame_contributor' AND before->'absorbed'->>'id' = $2`, dropped.FoldID, strconv.FormatInt(key, 10))
		if err != nil {
			return err
		}
		if len(intos) == 0 {
			u.problem("galgame_contributor", key, UnfoldGone, nil)
			return nil
		}
		into := intos[0]
		if target, err = ledgerKey(into.RowKey, "id"); err != nil {
			return err
		}
		var absorbed struct {
			RevisionCount int `json:"revision_count"`
		}
		if err := json.Unmarshal(parts.Absorbed, &absorbed); err != nil {
			return err
		}
		if err := execute(ctx, u.tx, `UPDATE galgame_merge_fold_row SET before = jsonb_set(before, '{revision_count}',
			to_jsonb(GREATEST((before->>'revision_count')::int - $1, 0))) WHERE id = $2`, absorbed.RevisionCount, dropped.ID); err != nil {
			return err
		}
		if err := execute(ctx, u.tx, `UPDATE galgame_merge_fold_row SET before = jsonb_set(before, '{absorbed,revision_count}',
			to_jsonb(GREATEST((before->'absorbed'->>'revision_count')::int - $1, 0))) WHERE id = $2`, absorbed.RevisionCount, into.ID); err != nil {
			return err
		}
	}
	n, err := database.Exec(ctx, u.tx, unsumContributorSQL, string(parts.Survivor), string(parts.Absorbed), target)
	if err != nil {
		return err
	}
	if n == 0 {
		u.problem("galgame_contributor", key, UnfoldGone, nil)
	}
	return nil
}

// unsumAbsorbedBy reverses what a later fold added into one of its survivor's
// contributor rows from a row of this fold's, and drops that entry: the row
// itself is back on the old work.
func (u *unfolder) unsumAbsorbedBy(ctx context.Context, foldID, key int64) error {
	entrys, err := database.Rows[struct {
		ID     int64
		RowKey []byte
		Before []byte
	}](ctx, u.tx, `SELECT id, row_key, before FROM galgame_merge_fold_row WHERE fold_id = $1 AND action = 'summed'
		AND table_name = 'galgame_contributor' AND before->'absorbed'->>'id' = $2`, foldID, strconv.FormatInt(key, 10))
	if err != nil || len(entrys) == 0 {
		return err
	}
	entry := entrys[0]
	target, err := ledgerKey(entry.RowKey, "id")
	if err != nil {
		return err
	}
	var parts contributorParts
	if err := json.Unmarshal(entry.Before, &parts); err != nil {
		return err
	}
	if err := execute(ctx, u.tx, unsumContributorSQL, string(parts.Survivor), string(parts.Absorbed), target); err != nil {
		return err
	}
	return execute(ctx, u.tx, `DELETE FROM galgame_merge_fold_row WHERE id = $1`, entry.ID)
}

// unsumViews takes the old work's daily views back off wherever later folds
// summed them, and lowers those folds' snapshots by the same amount so their
// own undo moves only what was theirs.
func (u *unfolder) unsumViews(ctx context.Context, row foldRow) error {
	var bucket struct {
		Day   string `json:"day"`
		Count int    `json:"count"`
	}
	if err := json.Unmarshal(row.Before, &bucket); err != nil {
		return err
	}
	at, after := u.survivor, u.foldID
	for range 16 {
		e, err := u.later(ctx, "galgame_view_daily", row.RowKey, at, after)
		if err != nil {
			return err
		}
		if e == nil || e.Action != "summed" {
			break
		}
		if err := execute(ctx, u.tx, `UPDATE galgame_merge_fold_row SET before = jsonb_set(before, '{count}',
			to_jsonb(GREATEST((before->>'count')::int - $1, 0))) WHERE id = $2`, bucket.Count, e.ID); err != nil {
			return err
		}
		at, after = e.NewWork, e.FoldID
		u.touched[at] = true
	}
	if err := execute(ctx, u.tx, `UPDATE galgame_view_daily SET count = GREATEST(count - $1, 0) WHERE entity_id = $2 AND day = $3`,
		bucket.Count, at, bucket.Day); err != nil {
		return err
	}
	if err := execute(ctx, u.tx, `DELETE FROM galgame_view_daily WHERE entity_id = $1 AND day = $2 AND count = 0`, at, bucket.Day); err != nil {
		return err
	}
	return execute(ctx, u.tx, `
		INSERT INTO galgame_view_daily (entity_id, day, count) VALUES ($1, $2, $3)
		ON CONFLICT (entity_id, day) DO UPDATE SET count = galgame_view_daily.count + EXCLUDED.count`,
		u.old, bucket.Day, bucket.Count)
}

func (u *unfolder) repointFeed(ctx context.Context, row foldRow) error {
	key, err := ledgerKey(row.RowKey, "id")
	if err != nil {
		return err
	}
	var before struct {
		WorkID int    `json:"work_id"`
		Link   string `json:"link"`
	}
	if err := json.Unmarshal(row.Before, &before); err != nil {
		return err
	}
	at, carried, _, err := u.trace(ctx, "feed_activity", row.RowKey)
	if err != nil {
		return err
	}
	n, err := database.Exec(ctx, u.tx, `UPDATE feed_activity SET work_id = $1, link = $2 WHERE id = $3 AND work_id = $4`,
		before.WorkID, before.Link, key, at)
	if err != nil {
		return err
	}
	if n == 0 {
		u.problem("feed_activity", key, UnfoldGone, nil)
		return nil
	}
	u.report.Restored += n
	return u.void(ctx, carried...)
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

type FoldSummary struct {
	ID        int64
	OldWorkID int
	NewWorkID int
	FoldedAt  time.Time
	UndoneAt  *time.Time
	Moved     int
	Dropped   int
	Summed    int
	Repointed int
	Problems  []UnfoldProblem
}

// ListFolds pages the fold ledger newest first.
func (r *Folds) ListFolds(ctx context.Context, offset, limit int) ([]FoldSummary, int, error) {
	total, err := database.Value[int64](ctx, r.pool, `SELECT count(*) FROM galgame_merge_fold`)
	if err != nil {
		return nil, 0, err
	}
	rows, err := database.Rows[struct {
		ID        int64
		OldWorkID int
		NewWorkID int
		FoldedAt  time.Time
		UndoneAt  *time.Time
		Moved     int
		Dropped   int
		Summed    int
		Repointed int
		Problems  string
	}](ctx, r.pool, `
		SELECT f.id, f.old_work_id, f.new_work_id, f.folded_at, f.undone_at,
			COALESCE(f.undo_problems, '[]'::jsonb)::text AS problems,
			count(r.id) FILTER (WHERE r.action = 'moved') AS moved,
			count(r.id) FILTER (WHERE r.action = 'dropped') AS dropped,
			count(r.id) FILTER (WHERE r.action = 'summed') AS summed,
			count(r.id) FILTER (WHERE r.action = 'repointed') AS repointed
		FROM galgame_merge_fold f LEFT JOIN galgame_merge_fold_row r ON r.fold_id = f.id
		GROUP BY f.id ORDER BY f.id DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	out := make([]FoldSummary, 0, len(rows))
	for _, row := range rows {
		s := FoldSummary{ID: row.ID, OldWorkID: row.OldWorkID, NewWorkID: row.NewWorkID, FoldedAt: row.FoldedAt,
			UndoneAt: row.UndoneAt, Moved: row.Moved, Dropped: row.Dropped, Summed: row.Summed, Repointed: row.Repointed}
		if err := json.Unmarshal([]byte(row.Problems), &s.Problems); err != nil {
			return nil, 0, err
		}
		out = append(out, s)
	}
	return out, int(total), nil
}
