package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	draftModel "kun-galgame-api/internal/platform/topic/draft/model"
	"kun-galgame-api/internal/platform/topic/draft/repository/sqlcgen"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("draft: not found")

type TopicDraftRepository struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewTopicDraftRepository(pool *pgxpool.Pool) *TopicDraftRepository {
	return &TopicDraftRepository{pool: pool, q: sqlcgen.New(pool)}
}

func (r *TopicDraftRepository) Ready() bool { return r != nil && r.pool != nil }

func (r *TopicDraftRepository) CountByUser(ctx context.Context, userID int) (int64, error) {
	return r.q.CountDrafts(ctx, userID)
}

func orEmptyList(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage(`[]`)
	}
	return raw
}

// Create fills d with what was stored.
func (r *TopicDraftRepository) Create(ctx context.Context, d *draftModel.TopicDraft) (err error) {
	*d, err = r.q.CreateDraft(ctx, sqlcgen.CreateDraftParams{
		UserID: d.UserID, Title: d.Title, Content: d.Content, Category: d.Category, Sections: d.Sections,
		CoverImages: d.CoverImages, IsNSFW: d.IsNSFW, IsEntityCoverBlurred: d.IsEntityCoverBlurred,
		Polls: orEmptyList(d.Polls), Lotteries: orEmptyList(d.Lotteries),
		PrizeImageHashes: append([]string{}, d.PrizeImageHashes...),
	})
	return err
}

func (r *TopicDraftRepository) GetByIDForUser(ctx context.Context, id, userID int) (*draftModel.TopicDraft, error) {
	d, err := r.q.GetDraft(ctx, sqlcgen.GetDraftParams{ID: id, UserID: userID})
	if database.NoRows(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *TopicDraftRepository) DeleteForUser(ctx context.Context, id, userID int) (int64, error) {
	return r.q.DeleteDraft(ctx, sqlcgen.DeleteDraftParams{ID: id, UserID: userID})
}

type DraftKeysetRow = sqlcgen.ListDraftsRow

type DraftKeysetPos struct {
	Updated time.Time
	ID      int
}

func (r *TopicDraftRepository) FindKeysetForUser(ctx context.Context, userID, limit int, pos *DraftKeysetPos) ([]DraftKeysetRow, error) {
	in := sqlcgen.ListDraftsParams{UserID: userID, PageLimit: limit}
	if pos != nil {
		in.BeforeUpdated, in.BeforeID = &pos.Updated, pos.ID
	}
	return r.q.ListDrafts(ctx, in)
}
