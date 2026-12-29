package app

import (
	"kun-galgame-api/internal/infrastructure/database"
	websiteapiv1 "kun-galgame-api/internal/platform/website/apiv1"
	websiteRepo "kun-galgame-api/internal/platform/website/repository"
)

func (a *App) newWebsiteV1() *websiteapiv1.Service {
	cdn := ""
	if a.Config != nil {
		cdn = a.Config.NextMoeAPI.ImageCDNBase
	}
	return websiteapiv1.New(websiteRepo.NewStore(database.PoolOf(a.DB)), a.UserClient, a.ImageMeta, cdn)
}
