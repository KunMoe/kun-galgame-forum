package repository

import (
	"context"
	"encoding/json"

	permissionModel "kun-galgame-api/internal/platform/permission/model"
	"kun-galgame-api/internal/platform/permission/repository/sqlcgen"

	"github.com/jackc/pgx/v5/pgxpool"
)

func writeAudit(ctx context.Context, q *sqlcgen.Queries, operatorID int, subjectKind, subject string, before, after []permissionModel.AuditDelta) error {
	row := buildAuditRow(operatorID, subjectKind, subject, before, after)
	beforeRows, err := json.Marshal(row.BeforeRows)
	if err != nil {
		return err
	}
	afterRows, err := json.Marshal(row.AfterRows)
	if err != nil {
		return err
	}
	return q.WriteAudit(ctx, sqlcgen.WriteAuditParams{
		OperatorID: row.OperatorID, SubjectKind: row.SubjectKind, Subject: row.Subject, Action: row.Action,
		BeforeRows: beforeRows, AfterRows: afterRows,
	})
}

func buildAuditRow(operatorID int, subjectKind, subject string, before, after []permissionModel.AuditDelta) permissionModel.PermissionAuditLog {
	action := "replace"
	if len(after) == 0 {
		action = "reset"
	}
	return permissionModel.PermissionAuditLog{
		OperatorID:  operatorID,
		SubjectKind: subjectKind,
		Subject:     subject,
		Action:      action,
		BeforeRows:  nonNilDeltas(before),
		AfterRows:   nonNilDeltas(after),
	}
}

func nonNilDeltas(d []permissionModel.AuditDelta) []permissionModel.AuditDelta {
	if d == nil {
		return []permissionModel.AuditDelta{}
	}
	return d
}

type PermissionAuditRepository struct {
	q *sqlcgen.Queries
}

func NewPermissionAuditRepository(pool *pgxpool.Pool) *PermissionAuditRepository {
	return &PermissionAuditRepository{q: sqlcgen.New(pool)}
}

func (r *PermissionAuditRepository) List(ctx context.Context, offset, limit int) ([]permissionModel.PermissionAuditLog, int64, error) {
	total, err := r.q.CountAudits(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.q.ListAudits(ctx, sqlcgen.ListAuditsParams{PageLimit: limit, PageOffset: offset})
	if err != nil {
		return nil, 0, err
	}
	out := make([]permissionModel.PermissionAuditLog, len(rows))
	for i, row := range rows {
		out[i] = permissionModel.PermissionAuditLog{
			ID: row.ID, OperatorID: row.OperatorID, SubjectKind: row.SubjectKind, Subject: row.Subject,
			Action: row.Action, CreatedAt: row.CreatedAt,
		}
		if err := json.Unmarshal(row.BeforeRows, &out[i].BeforeRows); err != nil {
			return nil, 0, err
		}
		if err := json.Unmarshal(row.AfterRows, &out[i].AfterRows); err != nil {
			return nil, 0, err
		}
	}
	return out, total, nil
}
