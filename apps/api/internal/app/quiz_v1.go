package app

import (
	"kun-galgame-api/internal/platform/moemoepoint"
	quizapiv1 "kun-galgame-api/internal/platform/quiz/apiv1"
	quizRepo "kun-galgame-api/internal/platform/quiz/repository"
)

func (a *App) newQuizV1() *quizapiv1.Service {
	if a.Pool == nil || a.UserClient == nil {
		return nil
	}
	cdn := ""
	if a.Config != nil {
		cdn = a.Config.NextMoeAPI.ImageCDNBase
	}
	convert := a.contentConverter(cdn)
	var award quizapiv1.AwardFunc
	if a.TopicAward != nil {
		award = quizapiv1.AwardFunc(a.TopicAward)
	} else {
		award = moemoepoint.Award
	}
	return quizapiv1.New(
		quizRepo.NewStore(a.Pool),
		a.UserClient,
		convert,
		a.TrustCheck,
		a.TrustScan,
		award,
		func() quizapiv1.Catalog { return a.QuizCatalog },
		a.settingsStore(),
		cdn,
	)
}
