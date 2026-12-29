package apiv1

import (
	"context"

	pollModel "kun-galgame-api/internal/platform/topic/poll/model"
	pollRepo "kun-galgame-api/internal/platform/topic/poll/repository"
	"kun-galgame-api/internal/platform/topic/service"
)

func (p *Polls) notifyDroppedVotes(ctx context.Context, tx *pollRepo.Tx, editorID int, poll *pollModel.TopicPoll, title string, open bool,
	stored []pollModel.TopicPollOption, dropped []pollRepo.DroppedVote) error {
	if p.notify == nil || len(dropped) == 0 {
		return nil
	}
	labels := make(map[int]string, len(stored))
	for _, opt := range stored {
		labels[opt.ID] = opt.Text
	}
	return p.notify.EmitMany(ctx, tx.Conn(), service.DroppedVoteNotices(editorID, poll.TopicID, title, open, labels, dropped))
}
