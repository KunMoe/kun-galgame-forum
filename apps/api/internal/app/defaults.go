package app

import (
	"kun-galgame-api/internal/platform/galgame/creator"
	ratingRepo "kun-galgame-api/internal/platform/galgame/rating/repository"
	galgameRepo "kun-galgame-api/internal/platform/galgame/repository"
	"kun-galgame-api/internal/platform/message/notify"
	"kun-galgame-api/internal/platform/moemoepoint"
	"kun-galgame-api/internal/platform/setting"
	"kun-galgame-api/internal/platform/topic/ai"
	aiRepo "kun-galgame-api/internal/platform/topic/ai/repository"
	"kun-galgame-api/internal/platform/trust/gate"
	"kun-galgame-api/internal/platform/user/repository"
	"kun-galgame-api/internal/platform/user/service"
	"kun-galgame-api/internal/platform/user/state"
	"kun-galgame-api/pkg/oauthclient"
)

// fillDefaults makes what the caller left out and the pool or the configuration
// is enough for, so a test names only what it replaces.
func (a *App) fillDefaults() {
	if a.Award == nil {
		a.Award = moemoepoint.Award
	}
	if a.TrustCheck == nil {
		a.TrustCheck = gate.NewCheckService(nil)
	}
	if a.TrustScan == nil {
		a.TrustScan = gate.NewScanService(nil)
	}
	if a.OAuthClient == nil && a.Config.OAuth.ServerURL != "" {
		a.OAuthClient = oauthclient.NewClient(a.Config.OAuth)
	}
	if a.Pool == nil {
		return
	}
	if a.Settings == nil {
		a.Settings = setting.NewStore(a.Pool)
	}
	if a.UserState == nil {
		a.UserState = state.New(a.Pool)
	}
	if a.Notifier == nil {
		a.Notifier = notify.NewNotifier(a.Pool)
	}
	if a.TopicAI == nil {
		a.TopicAI = ai.NewTopicAI(nil, a.Settings, aiRepo.NewAIRepository(a.Pool))
	}
	stats := creator.NewStatsReader(nil, nil, galgameRepo.NewWorks(a.Pool))
	if a.UserService == nil {
		a.UserService = service.NewUserService(
			a.UserState, repository.NewUserStatsRepository(a.Pool), a.Redis, nil, stats, a.UserClient, nil,
		)
	}
	if a.CreatorService == nil && a.UserClient != nil {
		a.CreatorService = creator.New(ratingRepo.NewStore(a.Pool), stats, a.UserClient)
	}
}

// cdn is where images are served from.
func (a *App) cdn() string {
	if a.Config == nil {
		return ""
	}
	return a.Config.NextMoeAPI.ImageCDNBase
}

// serves is false for an App made only to print the specification.
func (a *App) serves() bool { return a.Pool != nil && a.UserClient != nil }
