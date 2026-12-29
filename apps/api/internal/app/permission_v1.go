package app

import (
	"kun-galgame-api/internal/infrastructure/database"
	permissionapiv1 "kun-galgame-api/internal/platform/permission/apiv1"
	permissionRepo "kun-galgame-api/internal/platform/permission/repository"
	permissionService "kun-galgame-api/internal/platform/permission/service"
)

func (a *App) newPermissionV1() *permissionapiv1.Service {
	if a.DB == nil || a.UserClient == nil {
		return permissionapiv1.New(nil, nil, nil, nil, "")
	}
	roles := permissionRepo.NewRolePermissionRepository(database.PoolOf(a.DB))
	users := permissionRepo.NewUserPermissionRepository(database.PoolOf(a.DB))
	sync := permissionService.NewPermissionOverrideSync(roles, users)
	cdn := ""
	if a.Config != nil {
		cdn = a.Config.NextMoeAPI.ImageCDNBase
	}
	return permissionapiv1.New(
		permissionService.NewRolePermissionService(roles, sync),
		permissionService.NewUserPermissionService(users, a.UserClient, sync),
		permissionRepo.NewPermissionAuditRepository(database.PoolOf(a.DB)),
		a.UserClient,
		cdn,
	)
}
