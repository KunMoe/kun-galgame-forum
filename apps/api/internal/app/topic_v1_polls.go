package app

import (
	msgRepo "kun-galgame-api/internal/platform/message/repository"
	msgService "kun-galgame-api/internal/platform/message/service"
	topicapiv1 "kun-galgame-api/internal/platform/topic/apiv1"
	topicRepo "kun-galgame-api/internal/platform/topic/repository"
	"kun-galgame-api/internal/platform/trust/gate"
)

func (a *App) newTopicV1Polls(reads *topicapiv1.Service) *topicapiv1.Polls {
	check := a.TrustCheck
	scan := a.TrustScan
	if check == nil {
		check = gate.NewCheckService(nil)
	}
	if scan == nil {
		scan = gate.NewScanService(nil)
	}
	var polls *topicRepo.PollRepository
	notify := a.Notifier
	if a.DB != nil {
		polls = topicRepo.NewPollRepository(a.DB)
		if notify == nil {
			notify = msgService.NewNotifier(msgRepo.NewMessageRepository(a.DB))
		}
	}
	return topicapiv1.NewPolls(reads, polls, check, scan, notify)
}
