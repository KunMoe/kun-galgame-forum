package app

import (
	"kun-galgame-api/internal/infrastructure/database"
	msgRepo "kun-galgame-api/internal/platform/message/repository"
	msgService "kun-galgame-api/internal/platform/message/service"
	"kun-galgame-api/internal/platform/moemoepoint"
	topicapiv1 "kun-galgame-api/internal/platform/topic/apiv1"

	"gorm.io/gorm"
)

func (a *App) newTopicV1Interactions(reads *topicapiv1.Service) *topicapiv1.Interactions {
	var (
		notify msgService.Notifier
		db     *gorm.DB
		award  topicapiv1.AwardFunc
	)
	if a != nil {
		db = a.DB
		notify = a.Notifier
		award = a.TopicAward
		if notify == nil && db != nil {
			notify = msgService.NewNotifier(msgRepo.NewMessageRepository(database.PoolOf(db)))
		}
	}
	if award == nil {
		award = moemoepoint.Award
	}
	return topicapiv1.NewInteractions(reads, db, notify, award)
}
