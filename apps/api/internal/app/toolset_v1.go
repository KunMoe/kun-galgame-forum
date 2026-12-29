package app

import (
	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/moemoepoint"
	toolsetapiv1 "kun-galgame-api/internal/platform/toolset/apiv1"
	toolsetRepo "kun-galgame-api/internal/platform/toolset/repository"
)

func (a *App) newToolsetV1() *toolsetapiv1.Service {
	if a.DB == nil || a.UserClient == nil {
		return nil
	}
	cdn := ""
	if a.Config != nil {
		cdn = a.Config.NextMoeAPI.ImageCDNBase
	}
	convert := a.contentConverter(cdn)
	var award toolsetapiv1.AwardFunc
	if a.TopicAward != nil {
		award = toolsetapiv1.AwardFunc(a.TopicAward)
	} else {
		award = moemoepoint.Award
	}
	return toolsetapiv1.New(
		toolsetRepo.NewStore(database.PoolOf(a.DB)),
		a.UserClient,
		convert,
		a.TrustCheck,
		a.TrustScan,
		a.Artifact,
		award,
		cdn,
	)
}
