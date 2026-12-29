package app

import (
	"kun-galgame-api/internal/platform/moemoepoint"
	topicapiv1 "kun-galgame-api/internal/platform/topic/apiv1"

	lotteryapiv1 "kun-galgame-api/internal/platform/topic/lottery/apiv1"
	lotteryService "kun-galgame-api/internal/platform/topic/lottery/service"
)

func (a *App) newTopicV1Lotteries(reads *topicapiv1.Service) *lotteryapiv1.Lotteries {
	award := a.TopicAward
	if award == nil {
		award = moemoepoint.Award
	}
	if a.LotteryService != nil {
		a.LotteryService.SetAward(lotteryService.AwardFunc(award))
	}
	return lotteryapiv1.NewLotteries(reads, a.LotteryService, a.TrustCheck, a.TrustScan, award, a.ImageMeta)
}
