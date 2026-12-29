package app

import (
	msgRepo "kun-galgame-api/internal/platform/message/repository"
	msgService "kun-galgame-api/internal/platform/message/service"
	topicapiv1 "kun-galgame-api/internal/platform/topic/apiv1"

	"kun-galgame-api/internal/platform/trust/gate"

	pollapiv1 "kun-galgame-api/internal/platform/topic/poll/apiv1"
	pollRepo "kun-galgame-api/internal/platform/topic/poll/repository"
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
	if a.DB != nil {
		polls = pollRepo.NewPollRepository(a.DB)
		if notify == nil {
			notify = msgService.NewNotifier(msgRepo.NewMessageRepository(a.DB))
		}
	}
	return pollapiv1.NewPolls(reads, polls, check, scan, notify)
}
