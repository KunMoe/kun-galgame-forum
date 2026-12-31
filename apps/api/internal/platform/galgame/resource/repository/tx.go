package repository

import (
	"context"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/galgame/model"
	workRepo "kun-galgame-api/internal/platform/galgame/repository"
	"kun-galgame-api/internal/platform/galgame/resource/repository/sqlcgen"

	"github.com/jackc/pgx/v5"
)

// Tx is what a resource write may do inside one transaction, the work's own row
// included.
type Tx struct {
	Work *workRepo.Tx
	q    *sqlcgen.Queries
}

func (s *Store) InTx(ctx context.Context, fn func(tx *Tx) error) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		return fn(&Tx{Work: workRepo.On(tx), q: s.q.WithTx(tx)})
	})
}

// Conn hands the transaction to another module's write.
func (tx *Tx) Conn() database.Conn { return tx.Work.Conn() }

// Create fills row with what was stored.
func (tx *Tx) Create(ctx context.Context, row *model.GalgameResource) (err error) {
	*row, err = tx.q.CreateResource(ctx, sqlcgen.CreateResourceParams{
		Type: row.Type, Language: row.Language, Platform: row.Platform, Title: row.Title, VersionLabel: row.VersionLabel,
		Languages: row.Languages, Platforms: row.Platforms, Runtimes: row.Runtimes,
		Size: row.Size, Code: row.Code, Password: row.Password, Note: row.Note, WorkID: row.WorkID, UserID: row.UserID,
		Provider: append([]string{}, row.Provider...), ProviderName: append([]string{}, row.ProviderName...),
	})
	return err
}

func (tx *Tx) SetProviders(ctx context.Context, resourceID int, providers, names []string) error {
	return tx.q.SetProviders(ctx, sqlcgen.SetProvidersParams{
		Provider: append([]string{}, providers...), ProviderName: append([]string{}, names...), ID: resourceID,
	})
}

func (tx *Tx) CreateLinks(ctx context.Context, resourceID int, urls []string) error {
	if len(urls) == 0 {
		return nil
	}
	return tx.q.AddLinks(ctx, sqlcgen.AddLinksParams{ResourceID: resourceID, Urls: urls})
}

// ReplaceLinks swaps the whole list in the given order.
func (tx *Tx) ReplaceLinks(ctx context.Context, resourceID int, urls []string) error {
	return tx.q.ReplaceLinks(ctx, sqlcgen.ReplaceLinksParams{ResourceID: resourceID, Urls: append([]string{}, urls...)})
}

func (tx *Tx) MarkLinksExpired(ctx context.Context, linkIDs []int, at time.Time) error {
	if len(linkIDs) == 0 {
		return nil
	}
	return tx.q.ExpireLinks(ctx, sqlcgen.ExpireLinksParams{At: at, Ids: linkIDs})
}

func (tx *Tx) ClearLinkExpiry(ctx context.Context, resourceID int) error {
	return tx.q.ClearLinkExpiry(ctx, resourceID)
}

func (tx *Tx) Patch(ctx context.Context, id int, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	fields["updated"] = database.Now
	return found(database.UpdateColumns(ctx, tx.Conn(), "galgame_resource", id, fields))
}

func (tx *Tx) Delete(ctx context.Context, id int) error {
	return found(tx.q.DeleteResource(ctx, id))
}

func (tx *Tx) RecordDeletion(ctx context.Context, resourceID, actorID int, reason *string) error {
	return tx.q.RecordDeletion(ctx, sqlcgen.RecordDeletionParams{ActorID: actorID, Reason: reason, ResourceID: resourceID})
}

func changed(ids []int, err error) (int, bool, error) {
	if err != nil || len(ids) == 0 {
		return 0, false, err
	}
	return ids[0], true, nil
}

func (tx *Tx) InsertLike(ctx context.Context, resourceID, userID int) (int, bool, error) {
	return changed(tx.q.AddLike(ctx, sqlcgen.AddLikeParams{ResourceID: resourceID, UserID: userID}))
}

func (tx *Tx) DeleteLike(ctx context.Context, resourceID, userID int) (int, bool, error) {
	return changed(tx.q.RemoveLike(ctx, sqlcgen.RemoveLikeParams{ResourceID: resourceID, UserID: userID}))
}

func (tx *Tx) AdjustLikeCount(ctx context.Context, resourceID, delta int) error {
	return tx.q.AdjustLikeCount(ctx, sqlcgen.AdjustLikeCountParams{Delta: delta, ID: resourceID})
}

func (tx *Tx) SetStatus(ctx context.Context, resourceID, status int) error {
	return tx.q.SetStatus(ctx, sqlcgen.SetStatusParams{Status: status, ID: resourceID})
}
