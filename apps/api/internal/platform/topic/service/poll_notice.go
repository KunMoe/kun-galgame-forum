package service

import (
	"fmt"
	"strings"

	msgModel "kun-galgame-api/internal/platform/message/model"
	msgService "kun-galgame-api/internal/platform/message/service"

	pollRepo "kun-galgame-api/internal/platform/topic/poll/repository"
)

// DroppedVoteNotices takes dropped sorted by user, so each voter's options are one run.
func DroppedVoteNotices(editorID, topicID int, title string, open bool, labels map[int]string,
	dropped []pollRepo.DroppedVote) []msgService.Spec {
	var specs []msgService.Spec
	for start := 0; start < len(dropped); {
		end := start
		var quoted []string
		for end < len(dropped) && dropped[end].UserID == dropped[start].UserID {
			quoted = append(quoted, "「"+labels[dropped[end].OptionID]+"」")
			end++
		}
		voter := dropped[start]
		content := fmt.Sprintf("您在投票「%s」中选择的选项 %s 已被删除", title, strings.Join(quoted, ""))
		switch {
		case voter.Kept:
			content += ", 您的其余选择仍然有效"
		case open:
			content += ", 您的投票已清空, 可以重新投票"
		default:
			content += ", 您的投票已清空"
		}
		specs = append(specs, msgService.Spec{
			SenderID:   editorID,
			ReceiverID: voter.UserID,
			Kind:       msgService.NotifyPollOptionGone,
			Content:    content,
			TopicID:    topicID,
			Ref:        msgModel.PollOptionRef(voter.OptionID, topicID),
		})
		start = end
	}
	return specs
}
