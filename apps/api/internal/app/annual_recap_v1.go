package app

import (
	"kun-galgame-api/internal/platform/annualrecap"
	annualrecapapiv1 "kun-galgame-api/internal/platform/annualrecap/apiv1"
	"kun-galgame-api/internal/platform/moemoepoint"
)

func (a *App) newAnnualRecapV1() *annualrecapapiv1.Service {
	if a.Pool == nil || a.UserClient == nil {
		return nil
	}
	cdn := ""
	if a.Config != nil {
		cdn = a.Config.NextMoeAPI.ImageCDNBase
	}
	award := func(userID, delta int, reason, ref, key string) error {
		if a.AnnualRecapAward != nil {
			return a.AnnualRecapAward(userID, delta, reason, ref, key)
		}
		return moemoepoint.AwardSync(userID, delta, reason, ref, key)
	}
	return annualrecapapiv1.New(annualrecap.NewStore(a.Pool), a.UserClient, func() annualrecapapiv1.Works {
		if a.QuizCatalog == nil {
			return nil
		}
		return a.QuizCatalog
	}, award, cdn)
}
