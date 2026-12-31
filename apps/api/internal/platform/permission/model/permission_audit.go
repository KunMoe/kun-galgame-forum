package model

import "time"

type PermissionAuditLog struct {
	ID          int64
	OperatorID  int
	SubjectKind string
	Subject     string
	Action      string
	BeforeRows  []AuditDelta
	AfterRows   []AuditDelta
	CreatedAt   time.Time
}

type AuditDelta struct {
	Permission string `json:"permission"`
	Effect     string `json:"effect"`
}
