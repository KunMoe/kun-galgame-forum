package apiv1

import (
	"context"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/topic/model"
	pollRepo "kun-galgame-api/internal/platform/topic/poll/repository"
	"kun-galgame-api/internal/platform/topic/service"

	"gorm.io/gorm"
)

func (p *Polls) notifyDroppedVotes(ctx context.Context, tx *gorm.DB, editorID int, poll *model.TopicPoll, title string, open bool,
	stored []model.TopicPollOption, dropped []pollRepo.DroppedVote) error {
	if p.notify == nil || len(dropped) == 0 {
		return nil
	}
	labels := make(map[int]string, len(stored))
	for _, opt := range stored {
		labels[opt.ID] = opt.Text
	}
	return p.notify.EmitMany(ctx, database.ConnOf(tx), service.DroppedVoteNotices(editorID, poll.TopicID, title, open, labels, dropped))
}
