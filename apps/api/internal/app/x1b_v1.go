package app

import (
	sectionapiv1 "kun-galgame-api/internal/platform/topic/section/apiv1"
	sectionRepo "kun-galgame-api/internal/platform/topic/section/repository"
)

func (a *App) newSectionV1() *sectionapiv1.Service {
	if a.Pool == nil || a.UserClient == nil {
		return nil
	}
	cdn := ""
	if a.Config != nil {
		cdn = a.Config.NextMoeAPI.ImageCDNBase
	}
	return sectionapiv1.New(sectionRepo.NewSectionRepository(a.Pool), a.UserClient, a.ImageMeta, cdn)
}
