package repository

import (
	"context"
	"encoding/json"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
)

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
