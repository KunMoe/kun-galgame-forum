package repository

import (
	"context"

	"kun-galgame-api/internal/infrastructure/database"
	permissionModel "kun-galgame-api/internal/platform/permission/model"
	"kun-galgame-api/internal/platform/permission/repository/sqlcgen"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RolePermissionRepository struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewRolePermissionRepository(pool *pgxpool.Pool) *RolePermissionRepository {
	return &RolePermissionRepository{pool: pool, q: sqlcgen.New(pool)}
}

func (r *RolePermissionRepository) ListAll(ctx context.Context) ([]permissionModel.RolePermissionOverride, error) {
	return r.q.ListRoleOverrides(ctx)
}

// Validation reads rows of more than one role (moderator ⊆ admin), so the read,
// the judgement and the write share one lock or two writers can break it.
func (r *RolePermissionRepository) Replace(ctx context.Context, operatorUID int, plan func([]permissionModel.RolePermissionOverride) ([]permissionModel.RoleReplacement, error)) error {
	return database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if err := q.LockRoleOverrides(ctx); err != nil {
			return err
		}
		current, err := q.ListRoleOverrides(ctx)
		if err != nil {
			return err
		}
		next, err := plan(current)
		if err != nil {
			return err
		}
		for _, rep := range next {
			var before []permissionModel.RolePermissionOverride
			for _, row := range current {
				if row.Role == rep.Role {
					before = append(before, row)
				}
			}
			if err := q.DeleteRoleOverrides(ctx, rep.Role); err != nil {
				return err
			}
			for _, row := range rep.Rows {
				if err := q.AddRoleOverride(ctx, sqlcgen.AddRoleOverrideParams{
					Role: rep.Role, Permission: row.Permission, Effect: row.Effect, UpdatedBy: operatorUID,
				}); err != nil {
					return err
				}
			}
			if err := writeAudit(ctx, q, operatorUID, "role", rep.Role, roleRowsToDeltas(before), roleRowsToDeltas(rep.Rows)); err != nil {
				return err
			}
		}
		return nil
	})
}

func roleRowsToDeltas(rows []permissionModel.RolePermissionOverride) []permissionModel.AuditDelta {
	out := make([]permissionModel.AuditDelta, 0, len(rows))
	for _, r := range rows {
		out = append(out, permissionModel.AuditDelta{Permission: r.Permission, Effect: r.Effect})
	}
	return out
}
