package app

import (
	"kun-galgame-api/internal/platform/annualrecap"
	annualrecapapiv1 "kun-galgame-api/internal/platform/annualrecap/apiv1"
	authapiv1 "kun-galgame-api/internal/platform/auth/apiv1"
	"kun-galgame-api/internal/platform/galgame/workrepr"
	messageapiv1 "kun-galgame-api/internal/platform/message/apiv1"
	msgRepo "kun-galgame-api/internal/platform/message/repository"
	"kun-galgame-api/internal/platform/moemoepoint"
	permissionapiv1 "kun-galgame-api/internal/platform/permission/apiv1"
	permissionRepo "kun-galgame-api/internal/platform/permission/repository"
	permissionService "kun-galgame-api/internal/platform/permission/service"
	shopapiv1 "kun-galgame-api/internal/platform/shop/apiv1"
	userapiv1 "kun-galgame-api/internal/platform/user/apiv1"
	"kun-galgame-api/internal/platform/user/repository"
)

func (a *App) newUsers() *userapiv1.Users {
	d := userapiv1.Deps{
		Users:       a.UserService,
		Creators:    a.CreatorService,
		OAuth:       a.OAuthClient,
		Accounts:    a.UserClient,
		Community:   a.Community,
		Contributed: a.ContributedWorkIDs,
		Redis:       a.Redis,
		State:       a.UserState,
		Purge:       a.AdminPurge,
		CDN:         a.cdn(),

		DirectMessagesMoved: a.Config.Chat.Enabled,
	}
	if resources := a.newResources(); resources != nil {
		d.Resources = resources
	}
	if a.WallV1 != nil {
		d.Wall = a.WallV1
	}
	if a.Pool != nil {
		d.Content = repository.NewUserContentRepository(a.Pool)
		d.Paths = repository.NewMoemoepointPathRepository(a.Pool)
		d.UnviewedRecap = annualrecap.NewStore(a.Pool).UnviewedYear
		if a.ResourceCatalog != nil {
			d.Works = workrepr.NewHydrator(a.ResourceCatalog, a.Pool, a.cdn())
		}
	}
	return userapiv1.New(d)
}

func (a *App) newAccounts() *authapiv1.Service {
	if a.UserClient == nil {
		return authapiv1.New(nil, a.cdn())
	}
	return authapiv1.New(a.UserClient, a.cdn())
}

func (a *App) newMessages() *messageapiv1.Service {
	return messageapiv1.New(
		msgRepo.NewMessageRepository(a.Pool), msgRepo.NewChatRepository(a.Pool),
		a.UserClient, a.contentConverter(), a.cdn(), a.Messages, a.Config.Chat.Enabled,
	)
}

func (a *App) newPermissions() *permissionapiv1.Service {
	if !a.serves() {
		return permissionapiv1.New(nil, nil, nil, nil, "")
	}
	roles := permissionRepo.NewRolePermissionRepository(a.Pool)
	users := permissionRepo.NewUserPermissionRepository(a.Pool)
	sync := permissionService.NewPermissionOverrideSync(roles, users)
	return permissionapiv1.New(
		permissionService.NewRolePermissionService(roles, sync),
		permissionService.NewUserPermissionService(users, a.UserClient, sync),
		permissionRepo.NewPermissionAuditRepository(a.Pool),
		a.UserClient,
		a.cdn(),
	)
}

func (a *App) newShop() *shopapiv1.Service {
	if !a.serves() {
		return nil
	}
	return shopapiv1.New(a.UserClient, a.UserState.SetMoemoepoint)
}

func (a *App) newAnnualRecap() *annualrecapapiv1.Service {
	if !a.serves() {
		return nil
	}
	award := func(userID, delta int, reason, ref, key string) error {
		if a.AnnualRecapAward != nil {
			return a.AnnualRecapAward(userID, delta, reason, ref, key)
		}
		return moemoepoint.AwardSync(userID, delta, reason, ref, key)
	}
	return annualrecapapiv1.New(annualrecap.NewStore(a.Pool), a.UserClient, func() annualrecapapiv1.Works {
		if a.QuizCatalog == nil {
			return nil
		}
		return a.QuizCatalog
	}, award, a.cdn())
}
