package app

import (
	galgameRepo "kun-galgame-api/internal/platform/galgame/repository"
	resourceapiv1 "kun-galgame-api/internal/platform/galgame/resource/apiv1"
	resourceRepo "kun-galgame-api/internal/platform/galgame/resource/repository"
	"kun-galgame-api/internal/platform/moemoepoint"
)

func (a *App) newGalgameResourceV1() *resourceapiv1.Service {
	if a.Pool == nil || a.UserClient == nil {
		return nil
	}
	cdn := ""
	if a.Config != nil {
		cdn = a.Config.NextMoeAPI.ImageCDNBase
	}
	convert := a.contentConverter(cdn)
	var award resourceapiv1.AwardFunc
	if a.TopicAward != nil {
		award = resourceapiv1.AwardFunc(a.TopicAward)
	} else {
		award = moemoepoint.Award
	}
	return resourceapiv1.New(
		resourceRepo.NewStore(a.Pool),
		galgameRepo.NewWorks(a.Pool),
		a.UserClient,
		convert,
		a.TrustCheck,
		a.TrustScan,
		award,
		func() resourceapiv1.Catalog { return a.ResourceCatalog },
		func() resourceapiv1.ClaimFunc { return a.ResourceClaim },
		func() resourceapiv1.ShareChecker { return a.ResourceChecker },
		a.StoreLinks,
		cdn,
	)
}
