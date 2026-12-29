package app

import (
	"context"
	"log/slog"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/annualrecap"
	"kun-galgame-api/internal/platform/auth/oauth"
	ratingRepo "kun-galgame-api/internal/platform/galgame/rating/repository"
	galgameRepo "kun-galgame-api/internal/platform/galgame/repository"
	galgameService "kun-galgame-api/internal/platform/galgame/service"
	"kun-galgame-api/internal/platform/galgame/workrepr"
	purgeRepo "kun-galgame-api/internal/platform/purge/repository"
	userapiv1 "kun-galgame-api/internal/platform/user/apiv1"
	"kun-galgame-api/internal/platform/user/repository"
	"kun-galgame-api/internal/platform/user/service"
)

func (a *App) newUserV1() *userapiv1.Users {
	state := a.UserState
	users := a.UserService
	if users == nil && a.DB != nil {
		if state == nil {
			state = repository.NewStateRepository(database.PoolOf(a.DB))
		}
		galgameStats := galgameService.NewGalgameUserStatsService(nil, nil, galgameRepo.NewWorks(database.PoolOf(a.DB)))
		users = service.NewUserService(
			state, repository.NewUserStatsRepository(database.PoolOf(a.DB)), a.Redis, nil, galgameStats, a.UserClient, nil,
		)
		a.UserService = users
		if a.UserState == nil {
			a.UserState = state
		}
	}
	creators := a.CreatorService
	if creators == nil && a.DB != nil && a.UserClient != nil {
		creators = galgameService.NewCreatorService(
			ratingRepo.NewStore(database.PoolOf(a.DB)),
			galgameService.NewGalgameUserStatsService(nil, nil, galgameRepo.NewWorks(database.PoolOf(a.DB))),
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
	if a.DB != nil {
		content = repository.NewUserContentRepository(database.PoolOf(a.DB))
		paths = repository.NewMoemoepointPathRepository(database.PoolOf(a.DB))
	}
	var works *workrepr.Hydrator
	if a.DB != nil && a.ResourceCatalog != nil {
		works = workrepr.NewHydrator(a.ResourceCatalog, database.PoolOf(a.DB), cdn)
	}
	var unviewedRecap func(context.Context, int) (*int, error)
	if a.DB != nil {
		unviewedRecap = annualrecap.NewStore(a.DB).UnviewedYear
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

func expirePurgeArchive(repo *purgeRepo.PurgeRepository) func(context.Context) {
	return func(ctx context.Context) {
		n, err := repo.ExpireArchive(time.Now().Add(-purgeRepo.ArchiveRetention), 5000)
		if err != nil {
			slog.Error("清空存档过期清理失败", "deleted", n, "error", err)
			return
		}
		slog.Info("清空存档过期清理完成", "deleted", n)
	}
}
