package app

import (
	msgRepo "kun-galgame-api/internal/platform/message/repository"
	msgService "kun-galgame-api/internal/platform/message/service"
	topicapiv1 "kun-galgame-api/internal/platform/topic/apiv1"
	pollapiv1 "kun-galgame-api/internal/platform/topic/poll/apiv1"
	pollRepo "kun-galgame-api/internal/platform/topic/poll/repository"
	"kun-galgame-api/internal/platform/trust/gate"
)

func (a *App) newTopicV1Polls(reads *topicapiv1.Service) *pollapiv1.Polls {
	check := a.TrustCheck
	scan := a.TrustScan
	if check == nil {
		check = gate.NewCheckService(nil)
	}
	if scan == nil {
		scan = gate.NewScanService(nil)
	}
	var polls *pollRepo.PollRepository
	notify := a.Notifier
	if a.Pool != nil {
		polls = pollRepo.NewPollRepository(a.Pool)
		if notify == nil {
			notify = msgService.NewNotifier(msgRepo.NewMessageRepository(a.Pool))
		}
	}
	return pollapiv1.NewPolls(reads, polls, check, scan, notify)
}
