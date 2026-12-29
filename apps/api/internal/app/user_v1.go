package app

import (
	"context"

	"kun-galgame-api/internal/platform/annualrecap"
	"kun-galgame-api/internal/platform/auth/oauth"
	ratingRepo "kun-galgame-api/internal/platform/galgame/rating/repository"
	galgameRepo "kun-galgame-api/internal/platform/galgame/repository"
	galgameService "kun-galgame-api/internal/platform/galgame/service"
	"kun-galgame-api/internal/platform/galgame/workrepr"
	userapiv1 "kun-galgame-api/internal/platform/user/apiv1"
	"kun-galgame-api/internal/platform/user/repository"
	"kun-galgame-api/internal/platform/user/service"
)

func (a *App) newUserV1() *userapiv1.Users {
	state := a.UserState
	users := a.UserService
	if users == nil && a.Pool != nil {
		if state == nil {
			state = repository.NewStateRepository(a.Pool)
		}
		galgameStats := galgameService.NewGalgameUserStatsService(nil, nil, galgameRepo.NewWorks(a.Pool))
		users = service.NewUserService(
			state, repository.NewUserStatsRepository(a.Pool), a.Redis, nil, galgameStats, a.UserClient, nil,
		)
		a.UserService = users
		if a.UserState == nil {
			a.UserState = state
		}
	}
	creators := a.CreatorService
	if creators == nil && a.Pool != nil && a.UserClient != nil {
		creators = galgameService.NewCreatorService(
			ratingRepo.NewStore(a.Pool),
			galgameService.NewGalgameUserStatsService(nil, nil, galgameRepo.NewWorks(a.Pool)),
			a.UserClient,
		)
		a.CreatorService = creators
	}
	oauthClient := a.OAuthClient
	if oauthClient == nil && a.Config != nil && a.Config.OAuth.ServerURL != "" {
		oauthClient = oauth.NewClient(a.Config.OAuth)
		a.OAuthClient = oauthClient
	}
	cdn := ""
	if a.Config != nil {
		cdn = a.Config.NextMoeAPI.ImageCDNBase
	}
	if state == nil {
		state = a.UserState
	}
	var content *repository.UserContentRepository
	var paths *repository.MoemoepointPathRepository
	if a.Pool != nil {
		content = repository.NewUserContentRepository(a.Pool)
		paths = repository.NewMoemoepointPathRepository(a.Pool)
	}
	var works *workrepr.Hydrator
	if a.Pool != nil && a.ResourceCatalog != nil {
		works = workrepr.NewHydrator(a.ResourceCatalog, a.Pool, cdn)
	}
	var unviewedRecap func(context.Context, int) (*int, error)
	if a.Pool != nil {
		unviewedRecap = annualrecap.NewStore(a.Pool).UnviewedYear
	}
	return userapiv1.New(userapiv1.Deps{
		Users:         users,
		Creators:      creators,
		OAuth:         oauthClient,
		Accounts:      a.UserClient,
		Content:       content,
		Paths:         paths,
		Works:         works,
		Resources:     a.newGalgameResourceV1(),
		Community:     a.Community,
		Wall:          a.WallV1,
		Contributed:   a.ContributedWorkIDs,
		UnviewedRecap: unviewedRecap,
		Redis:         a.Redis,
		State:         state,
		Purge:         a.AdminPurge,
		CDN:           cdn,

		DirectMessagesMoved: a.Config != nil && a.Config.Chat.Enabled,
	})
}
