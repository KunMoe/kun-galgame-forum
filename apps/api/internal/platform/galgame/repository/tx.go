package repository

import (
	"context"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/galgame/repository/sqlcgen"

	"github.com/jackc/pgx/v5"
)

// Tx is what a write may do to a work's local row inside one transaction. The
// resource store embeds it in its own.
type Tx struct {
	conn database.Conn
	q    *sqlcgen.Queries
}

// On joins a transaction another module opened.
func On(conn database.Conn) *Tx { return &Tx{conn: conn, q: sqlcgen.New(conn)} }

func (r *Works) InTx(ctx context.Context, fn func(tx *Tx) error) error {
	return database.InTx(ctx, r.pool, func(tx pgx.Tx) error { return fn(On(tx)) })
}

// Conn hands the transaction to another module's write.
func (tx *Tx) Conn() database.Conn { return tx.conn }

func (tx *Tx) EnsureLocal(ctx context.Context, workID int) error { return tx.q.AddWork(ctx, workID) }

func (tx *Tx) SetCreatorIfUnset(ctx context.Context, workID, userID int) error {
	return tx.q.SetCreatorIfUnset(ctx, sqlcgen.SetCreatorIfUnsetParams{UserID: userID, ID: workID})
}

func (tx *Tx) LocalPublished(ctx context.Context, workID int) (bool, error) {
	return tx.q.IsPublished(ctx, workID)
}

func (tx *Tx) PublishLocal(ctx context.Context, workID int) error { return tx.q.Publish(ctx, workID) }

// changed reads the id of the row an idempotent write inserted or deleted.
func changed(ids []int, err error) (int, bool, error) {
	if err != nil || len(ids) == 0 {
		return 0, false, err
	}
	return ids[0], true, nil
}

func (tx *Tx) InsertLike(ctx context.Context, userID, workID int) (int, bool, error) {
	return changed(tx.q.AddLike(ctx, sqlcgen.AddLikeParams{UserID: userID, WorkID: workID}))
}

func (tx *Tx) DeleteLike(ctx context.Context, userID, workID int) (int, bool, error) {
	return changed(tx.q.RemoveLike(ctx, sqlcgen.RemoveLikeParams{UserID: userID, WorkID: workID}))
}

func (tx *Tx) AdjustLikeCount(ctx context.Context, workID, delta int) error {
	return tx.q.AdjustLikeCount(ctx, sqlcgen.AdjustLikeCountParams{Delta: delta, ID: workID})
}

func (tx *Tx) AdjustFavoriteCounts(ctx context.Context, workIDs []int, delta int) error {
	if len(workIDs) == 0 {
		return nil
	}
	return tx.q.AdjustFavoriteCounts(ctx, sqlcgen.AdjustFavoriteCountsParams{Delta: delta, Ids: workIDs})
}

func (tx *Tx) AdjustResourceCount(ctx context.Context, workID, delta int) error {
	return tx.q.AdjustResourceCount(ctx, sqlcgen.AdjustResourceCountParams{Delta: delta, ID: workID})
}

func (tx *Tx) TouchResourceUpdate(ctx context.Context, workID int) error {
	return tx.q.TouchResources(ctx, workID)
}
