package app

import (
	appreleaseapiv1 "kun-galgame-api/internal/platform/apprelease/apiv1"
	friendlinkapiv1 "kun-galgame-api/internal/platform/friendlink/apiv1"
	friendRepo "kun-galgame-api/internal/platform/friendlink/repository"
)

func (a *App) newFriendLinkV1() *friendlinkapiv1.Service {
	if a.Pool == nil {
		return nil
	}
	cdn := ""
	if a.Config != nil {
		cdn = a.Config.NextMoeAPI.ImageCDNBase
	}
	return friendlinkapiv1.New(friendRepo.NewFriendLinkRepository(a.Pool), a.ImageMeta, cdn)
}

func (a *App) newAppReleaseV1() *appreleaseapiv1.Service {
	return appreleaseapiv1.New(a.settingsStore())
}
