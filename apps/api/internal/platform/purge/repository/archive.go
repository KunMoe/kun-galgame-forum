package repository

import (
	"context"
	"errors"
	"time"

	"kun-galgame-api/internal/infrastructure/database"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var ErrPurgeNotArchived = errors.New("purge: the archive holds no rows for this purge id")

const ArchiveRetention = 30 * 24 * time.Hour

type RestoreRow struct {
	TableName string
	Operation string
	Archived  int64
	Restored  int64
}

type LocalRestore struct {
	TargetUserID    int
	AlreadyRestored bool
	Rows            []RestoreRow
}

// RestoreArchive runs migration 120's user_purge_restore, which needs a
// superuser connection. Without commit the transaction is rolled back after
// the report is read.
func (r *PurgeRepository) RestoreArchive(ctx context.Context, purgeID uuid.UUID, commit bool) (LocalRestore, error) {
	heads, err := database.Rows[struct {
		TargetUserID int
		Pending      int64
	}](ctx, r.pool, `SELECT target_user_id, count(*) FILTER (WHERE restored_at IS NULL) AS pending
		FROM user_purge_archive WHERE purge_id = $1 GROUP BY target_user_id`, purgeID)
	if err != nil {
		return LocalRestore{}, err
	}
	if len(heads) == 0 {
		return LocalRestore{}, ErrPurgeNotArchived
	}
	out := LocalRestore{TargetUserID: heads[0].TargetUserID}
	if heads[0].Pending == 0 {
		out.AlreadyRestored = true
		return out, nil
	}
	errDryRun := errors.New("dry run")
	err = database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		var err error
		if out.Rows, err = database.Rows[RestoreRow](ctx, tx, `SELECT * FROM user_purge_restore($1)`, purgeID); err != nil {
			return err
		}
		if !commit {
			return errDryRun
		}
		return nil
	})
	if err != nil && !errors.Is(err, errDryRun) {
		return LocalRestore{}, err
	}
	return out, nil
}

// Rows of one purge share created_at, the purging transaction's start, so a
// purge expires whole.
func (r *PurgeRepository) ExpireArchive(ctx context.Context, cutoff time.Time, batch int) (int64, error) {
	var total int64
	for {
		n, err := database.Exec(ctx, r.pool, `DELETE FROM user_purge_archive WHERE id IN (
			SELECT id FROM user_purge_archive WHERE created_at < $1 ORDER BY id LIMIT $2)`, cutoff, batch)
		total += n
		if err != nil || n < int64(batch) {
			return total, err
		}
	}
}

// UserRatingIDs lists the user's ratings in the mirror. The purge deletes them
// on NextMoe instead of here.
func (r *PurgeRepository) UserRatingIDs(ctx context.Context, userID int) ([]int, error) {
	return database.Column[int](ctx, r.pool, `SELECT id FROM galgame_rating WHERE user_id = $1 ORDER BY id`, userID)
}
