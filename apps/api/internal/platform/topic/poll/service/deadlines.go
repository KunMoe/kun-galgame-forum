// Package service tells the voters what happened to a poll.
package service

import (
	"context"
	"fmt"
	"log/slog"

	msgModel "kun-galgame-api/internal/platform/message/model"
	msgService "kun-galgame-api/internal/platform/message/service"
	"kun-galgame-api/internal/platform/topic/poll/repository"
)

const closedBatch = 50

type Deadlines struct {
	polls  *repository.PollRepository
	notify msgService.Notifier
}

func NewDeadlines(polls *repository.PollRepository, notify msgService.Notifier) *Deadlines {
	return &Deadlines{polls: polls, notify: notify}
}

// Sweep tells the voters of every poll whose deadline passed, once, and answers
// how many polls that was.
func (d *Deadlines) Sweep(ctx context.Context) int {
	polls, err := d.polls.ClaimClosed(ctx, closedBatch)
	if err != nil {
		slog.Warn("投票截止扫描失败", "error", err)
		return 0
	}
	for _, poll := range polls {
		voterIDs, err := d.polls.VoterIDs(ctx, poll.ID)
		if err != nil {
			slog.Warn("获取投票参与者失败", "poll_id", poll.ID, "error", err)
			continue
		}
		specs := make([]msgService.Spec, 0, len(voterIDs))
		for _, uid := range voterIDs {
			specs = append(specs, msgService.Spec{
				SenderID:   poll.UserID,
				ReceiverID: uid,
				Kind:       msgService.NotifyPollClosed,
				Content:    fmt.Sprintf("您参与的投票「%s」已经截止, 可以查看结果了", poll.Title),
				TopicID:    poll.TopicID,
				Ref:        msgModel.PollRef(poll.ID, poll.TopicID),
			})
		}
		if err := d.notify.EmitMany(ctx, nil, specs); err != nil {
			slog.Warn("投票截止通知发送失败", "poll_id", poll.ID, "error", err)
		}
	}
	return len(polls)
}
