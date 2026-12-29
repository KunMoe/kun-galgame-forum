package repository

import (
	"context"
	"encoding/json"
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

func stateOf(row sqlcgen.GetStateRow) (*model.KungalUserState, error) {
	s := &model.KungalUserState{
		UserID: row.UserID, Moemoepoint: row.Moemoepoint, DailyCheckIn: row.DailyCheckIn,
		DailyImageCount: row.DailyImageCount, DailyToolsetUploadCount: row.DailyToolsetUploadCount,
		DailyToolsetUploadBytes: row.DailyToolsetUploadBytes, CreatedAt: row.CreatedAt,
	}
	return s, json.Unmarshal(row.MutedNotificationTypes, &s.MutedNotificationTypes)
}

func (r *StateRepository) FindByID(ctx context.Context, userID int) (*model.KungalUserState, error) {
	row, err := r.q.GetState(ctx, userID)
	if err != nil {
		return nil, err
	}
	return stateOf(row)
}

func (r *StateRepository) LockForUpdate(ctx context.Context, tx database.Conn, userID int) (*model.KungalUserState, error) {
	row, err := sqlcgen.New(tx).LockState(ctx, userID)
	if err != nil {
		return nil, err
	}
	return stateOf(sqlcgen.GetStateRow(row))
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
	var raw json.RawMessage
	var err error
	if muted {
		raw, err = r.q.MuteType(ctx, sqlcgen.MuteTypeParams{Type: key, UserID: userID})
	} else {
		raw, err = r.q.UnmuteType(ctx, sqlcgen.UnmuteTypeParams{Type: key, UserID: userID})
	}
	if err != nil {
		return nil, err
	}
	keys := []string{}
	return keys, json.Unmarshal(raw, &keys)
}

func (r *StateRepository) UpdateMutedTypes(ctx context.Context, userID int, keys []string) error {
	if keys == nil {
		keys = []string{}
	}
	raw, err := json.Marshal(keys)
	if err != nil {
		return err
	}
	return r.q.SetMutedTypes(ctx, sqlcgen.SetMutedTypesParams{Types: raw, UserID: userID})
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
