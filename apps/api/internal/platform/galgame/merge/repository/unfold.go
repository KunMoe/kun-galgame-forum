package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"kun-galgame-api/internal/infrastructure/database"

	"github.com/jackc/pgx/v5"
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
