package model

import "kun-galgame-api/internal/platform/permission/repository/sqlcgen"

type (
	RolePermissionOverride = sqlcgen.RolePermissionOverride
	UserPermissionOverride = sqlcgen.UserPermissionOverride
)

type RoleReplacement struct {
	Role string
	Rows []RolePermissionOverride
}
