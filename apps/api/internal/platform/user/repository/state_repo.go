package repository

import (
	"context"
	"errors"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/user/model"
	"kun-galgame-api/internal/platform/user/repository/sqlcgen"

	"github.com/jackc/pgx/v5/pgxpool"
)

type StateRepository struct {
	q *sqlcgen.Queries
}

func NewStateRepository(pool *pgxpool.Pool) *StateRepository {
	return &StateRepository{q: sqlcgen.New(pool)}
}

func (r *StateRepository) Ensure(ctx context.Context, userID int) error {
	if userID <= 0 {
		return errors.New("invalid userID")
	}
	return r.q.EnsureState(ctx, userID)
}

func stateOf(row sqlcgen.GetStateRow) *model.KungalUserState {
	return &model.KungalUserState{
		UserID: row.UserID, Moemoepoint: row.Moemoepoint, DailyCheckIn: row.DailyCheckIn,
		DailyImageCount: row.DailyImageCount, DailyToolsetUploadCount: row.DailyToolsetUploadCount,
		DailyToolsetUploadBytes: row.DailyToolsetUploadBytes, CreatedAt: row.CreatedAt, MutedNotificationTypes: row.MutedNotificationTypes,
	}
}

func (r *StateRepository) FindByID(ctx context.Context, userID int) (*model.KungalUserState, error) {
	row, err := r.q.GetState(ctx, userID)
	if err != nil {
		return nil, err
	}
	return stateOf(row), nil
}

// LockBalance holds the account's row until tx ends and answers what it has.
func (r *StateRepository) LockBalance(ctx context.Context, tx database.Conn, userID int) (int, error) {
	return sqlcgen.New(tx).LockBalance(ctx, userID)
}

func (r *StateRepository) CheckIn(ctx context.Context, userID int) (bool, error) {
	n, err := r.q.CheckIn(ctx, userID)
	return n > 0, err
}

func (r *StateRepository) ResetDailyCheckIn(ctx context.Context, userID int) error {
	return r.q.ResetDailyCheckIn(ctx, userID)
}

func (r *StateRepository) SetMoemoepoint(ctx context.Context, userID, balance int) error {
	return r.q.SetMoemoepoint(ctx, sqlcgen.SetMoemoepointParams{Balance: balance, UserID: userID})
}

func (r *StateRepository) SetMutedType(ctx context.Context, userID int, key string, muted bool) ([]string, error) {
	if muted {
		return r.q.MuteType(ctx, sqlcgen.MuteTypeParams{Type: key, UserID: userID})
	}
	return r.q.UnmuteType(ctx, sqlcgen.UnmuteTypeParams{Type: key, UserID: userID})
}

func (r *StateRepository) UpdateMutedTypes(ctx context.Context, userID int, keys []string) error {
	if keys == nil {
		keys = []string{}
	}
	return r.q.SetMutedTypes(ctx, sqlcgen.SetMutedTypesParams{Types: keys, UserID: userID})
}

// ProfileSignInRequired is false for an account this site has never seen.
func (r *StateRepository) ProfileSignInRequired(ctx context.Context, userID int) (bool, error) {
	required, err := r.q.IsProfileSignInRequired(ctx, userID)
	if database.NoRows(err) {
		return false, nil
	}
	return required, err
}

func (r *StateRepository) SetProfileSignInRequired(ctx context.Context, userID int, required bool) error {
	return r.q.SetProfileSignInRequired(ctx, sqlcgen.SetProfileSignInRequiredParams{Required: required, UserID: userID})
}

// ResetDaily gives everyone their daily allowances back, and answers how many
// had used any.
func (r *StateRepository) ResetDaily(ctx context.Context) (int64, error) { return r.q.ResetDaily(ctx) }
