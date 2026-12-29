package repository

import (
	"context"
	"time"

	"kun-galgame-api/internal/platform/user/repository/sqlcgen"

	"github.com/jackc/pgx/v5/pgxpool"
)

type MoemoepointPathRepository struct {
	q *sqlcgen.Queries
}

func NewMoemoepointPathRepository(pool *pgxpool.Pool) *MoemoepointPathRepository {
	return &MoemoepointPathRepository{q: sqlcgen.New(pool)}
}

type TopicReplyRef struct {
	TopicID int64
	Floor   int
}

type GalgameRenumber struct {
	NewID   int64
	Created time.Time
}

func (r *MoemoepointPathRepository) TopicReplies(ctx context.Context, ids []int64) (map[int64]TopicReplyRef, error) {
	out := map[int64]TopicReplyRef{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.q.ListReplyRefs(ctx, ids)
	for _, row := range rows {
		out[int64(row.ID)] = TopicReplyRef{TopicID: int64(row.TopicID), Floor: row.Floor}
	}
	return out, err
}

func (r *MoemoepointPathRepository) TopicUpvoteTopics(ctx context.Context, ids []int64) (map[int64]int64, error) {
	out := map[int64]int64{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.q.ListUpvoteTopics(ctx, ids)
	for _, row := range rows {
		out[int64(row.ID)] = int64(row.TopicID)
	}
	return out, err
}

func (r *MoemoepointPathRepository) GalgameRenumbers(ctx context.Context, oldIDs []int64) (map[int64]GalgameRenumber, error) {
	out := map[int64]GalgameRenumber{}
	if len(oldIDs) == 0 {
		return out, nil
	}
	rows, err := r.q.ListRenumbers(ctx, oldIDs)
	for _, row := range rows {
		out[int64(row.OldID)] = GalgameRenumber{NewID: int64(row.NewID), Created: row.CreatedAt}
	}
	return out, err
}
