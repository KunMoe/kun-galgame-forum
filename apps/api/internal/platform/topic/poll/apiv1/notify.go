package apiv1

import (
	"kun-galgame-api/internal/platform/topic/model"

	"kun-galgame-api/internal/platform/topic/service"

	"gorm.io/gorm"

	pollRepo "kun-galgame-api/internal/platform/topic/poll/repository"
)

func (p *Polls) notifyDroppedVotes(tx *gorm.DB, editorID int, poll *model.TopicPoll, title string, open bool,
	stored []model.TopicPollOption, dropped []pollRepo.DroppedVote) error {
	if p.notify == nil || len(dropped) == 0 {
		return nil
	}
	labels := make(map[int]string, len(stored))
	for _, opt := range stored {
		labels[opt.ID] = opt.Text
	}
	return p.notify.EmitMany(tx, service.DroppedVoteNotices(editorID, poll.TopicID, title, open, labels, dropped))
}
