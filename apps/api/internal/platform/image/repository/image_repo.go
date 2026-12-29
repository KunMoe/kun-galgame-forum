package repository

import (
	"context"

	"kun-galgame-api/internal/platform/image/repository/sqlcgen"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ImageRepository struct {
	q *sqlcgen.Queries
}

func NewImageRepository(pool *pgxpool.Pool) *ImageRepository {
	return &ImageRepository{q: sqlcgen.New(pool)}
}

func (r *ImageRepository) ReserveDaily(ctx context.Context, userID, limit int) (bool, error) {
	n, err := r.q.ReserveDaily(ctx, sqlcgen.ReserveDailyParams{UserID: userID, DailyLimit: limit})
	return n == 1, err
}

func (r *ImageRepository) RefundDaily(ctx context.Context, userID int) error {
	return r.q.RefundDaily(ctx, userID)
}
