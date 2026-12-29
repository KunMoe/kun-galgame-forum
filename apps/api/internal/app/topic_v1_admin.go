package app

import (
	"kun-galgame-api/internal/platform/moemoepoint"
	topicapiv1 "kun-galgame-api/internal/platform/topic/apiv1"

	lotteryRepo "kun-galgame-api/internal/platform/topic/lottery/repository"
	moderationapiv1 "kun-galgame-api/internal/platform/topic/moderation/apiv1"
)

func (a *App) newTopicV1Admin(reads *topicapiv1.Service) *moderationapiv1.AdminTopics {
	award := a.TopicAward
	if award == nil {
		award = moemoepoint.Award
	}
	var lots *lotteryRepo.LotteryRepository
	if a.LotteryService != nil {
		lots = a.LotteryService.Repo()
	}
	return moderationapiv1.NewAdminTopics(reads, lots, award)
}
