package app

import (
	"kun-galgame-api/internal/infrastructure/database"
	msgRepo "kun-galgame-api/internal/platform/message/repository"
	msgService "kun-galgame-api/internal/platform/message/service"
	"kun-galgame-api/internal/platform/moemoepoint"
	topicapiv1 "kun-galgame-api/internal/platform/topic/apiv1"
)

func (a *App) newTopicV1Interactions(reads *topicapiv1.Service) *topicapiv1.Interactions {
	var (
		notify msgService.Notifier
		award  topicapiv1.AwardFunc
	)
	if a != nil {
		notify = a.Notifier
		award = a.TopicAward
		if notify == nil && a.DB != nil {
			notify = msgService.NewNotifier(msgRepo.NewMessageRepository(database.PoolOf(a.DB)))
		}
	}
	if award == nil {
		award = moemoepoint.Award
	}
	return topicapiv1.NewInteractions(reads, notify, award)
}
