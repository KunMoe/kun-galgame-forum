package app

import (
	"kun-galgame-api/internal/infrastructure/database"
	sectionapiv1 "kun-galgame-api/internal/platform/topic/section/apiv1"
	sectionRepo "kun-galgame-api/internal/platform/topic/section/repository"
)

func (a *App) newSectionV1() *sectionapiv1.Service {
	if a.DB == nil || a.UserClient == nil {
		return nil
	}
	cdn := ""
	if a.Config != nil {
		cdn = a.Config.NextMoeAPI.ImageCDNBase
	}
	return sectionapiv1.New(sectionRepo.NewSectionRepository(database.PoolOf(a.DB)), a.UserClient, a.ImageMeta, cdn)
}
