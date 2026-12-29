package repository

import (
	"context"
	"time"

	"kun-galgame-api/internal/platform/user/repository/sqlcgen"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserStatsRepository struct {
	q *sqlcgen.Queries
}

func NewUserStatsRepository(pool *pgxpool.Pool) *UserStatsRepository {
	return &UserStatsRepository{q: sqlcgen.New(pool)}
}

type LocalProfileCounts = sqlcgen.CountProfileRow

func (r *UserStatsRepository) ProfileCounts(ctx context.Context, userID int, todayStart time.Time) (LocalProfileCounts, error) {
	return r.q.CountProfile(ctx, sqlcgen.CountProfileParams{UserID: userID, TodayStart: todayStart})
}

func (r *UserStatsRepository) CountUnreadMessages(ctx context.Context, userID int, mutedLocal []string) (int64, error) {
	if mutedLocal == nil {
		mutedLocal = []string{}
	}
	return r.q.CountUnreadMessages(ctx, sqlcgen.CountUnreadMessagesParams{ReceiverID: userID, Muted: mutedLocal})
}

func (r *UserStatsRepository) CountUnreadChatMessages(ctx context.Context, userID int) (int64, error) {
	return r.q.CountUnreadChatMessages(ctx, userID)
}
