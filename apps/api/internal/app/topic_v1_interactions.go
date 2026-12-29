package app

import (
	"kun-galgame-api/internal/platform/message/notify"
	"kun-galgame-api/internal/platform/moemoepoint"
	topicapiv1 "kun-galgame-api/internal/platform/topic/apiv1"
)

func (a *App) newTopicV1Interactions(reads *topicapiv1.Service) *topicapiv1.Interactions {
	var (
		notifier notify.Notifier
		award    topicapiv1.AwardFunc
	)
	if a != nil {
		notifier = a.Notifier
		award = a.TopicAward
		if notifier == nil && a.Pool != nil {
			notifier = notify.NewNotifier(a.Pool)
		}
	}
	if award == nil {
		award = moemoepoint.Award
	}
	return topicapiv1.NewInteractions(reads, notifier, award)
}
