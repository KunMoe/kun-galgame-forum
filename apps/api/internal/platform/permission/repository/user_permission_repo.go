package repository

import (
	"context"
	"strconv"

	"kun-galgame-api/internal/infrastructure/database"
	permissionModel "kun-galgame-api/internal/platform/permission/model"
	"kun-galgame-api/internal/platform/permission/repository/sqlcgen"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserPermissionRepository struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewUserPermissionRepository(pool *pgxpool.Pool) *UserPermissionRepository {
	return &UserPermissionRepository{pool: pool, q: sqlcgen.New(pool)}
}

func (r *UserPermissionRepository) ListAll(ctx context.Context) ([]permissionModel.UserPermissionOverride, error) {
	return r.q.ListAllUserOverrides(ctx)
}

func (r *UserPermissionRepository) ListForUser(ctx context.Context, userID int) ([]permissionModel.UserPermissionOverride, error) {
	return r.q.ListUserOverrides(ctx, userID)
}

func (r *UserPermissionRepository) Replace(ctx context.Context, userID, operatorUID int, plan func([]permissionModel.UserPermissionOverride) ([]permissionModel.UserPermissionOverride, error)) error {
	return database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if err := q.LockUserOverrides(ctx, userID); err != nil {
			return err
		}
		before, err := q.ListUserOverrides(ctx, userID)
		if err != nil {
			return err
		}
		rows, err := plan(before)
		if err != nil {
			return err
		}
		if err := q.DeleteUserOverrides(ctx, userID); err != nil {
			return err
		}
		for _, row := range rows {
			if err := q.AddUserOverride(ctx, sqlcgen.AddUserOverrideParams{
				UserID: userID, Permission: row.Permission, Effect: row.Effect, UpdatedBy: operatorUID,
			}); err != nil {
				return err
			}
		}
		return writeAudit(ctx, q, operatorUID, "user", strconv.Itoa(userID), userRowsToDeltas(before), userRowsToDeltas(rows))
	})
}

func userRowsToDeltas(rows []permissionModel.UserPermissionOverride) []permissionModel.AuditDelta {
	out := make([]permissionModel.AuditDelta, 0, len(rows))
	for _, r := range rows {
		out = append(out, permissionModel.AuditDelta{Permission: r.Permission, Effect: r.Effect})
	}
	return out
}
