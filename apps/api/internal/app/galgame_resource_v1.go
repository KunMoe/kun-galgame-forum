package app

import (
	galgameRepo "kun-galgame-api/internal/platform/galgame/repository"
	resourceapiv1x "kun-galgame-api/internal/platform/galgame/resource/apiv1"
	"kun-galgame-api/internal/platform/moemoepoint"
)

func (a *App) newGalgameResourceV1() *resourceapiv1x.Service {
	if a.DB == nil || a.UserClient == nil {
		return nil
	}
	cdn := ""
	if a.Config != nil {
		cdn = a.Config.NextMoeAPI.ImageCDNBase
	}
	convert := a.contentConverter(cdn)
	var award resourceapiv1x.AwardFunc
	if a.TopicAward != nil {
		award = resourceapiv1x.AwardFunc(a.TopicAward)
	} else {
		award = moemoepoint.Award
	}
	return resourceapiv1x.New(
		galgameRepo.NewResourceV1Store(a.DB),
		a.UserClient,
		convert,
		a.TrustCheck,
		a.TrustScan,
		award,
		func() resourceapiv1x.Catalog { return a.ResourceCatalog },
		func() resourceapiv1x.ClaimFunc { return a.ResourceClaim },
		func() resourceapiv1x.ShareChecker { return a.ResourceChecker },
		a.StoreLinks,
		cdn,
	)
}
