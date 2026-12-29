package apiv1

import (
	"context"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/content"
	msgModel "kun-galgame-api/internal/platform/message/model"
	msgRepo "kun-galgame-api/internal/platform/message/repository"
	msgService "kun-galgame-api/internal/platform/message/service"
	"kun-galgame-api/internal/platform/moemoepoint"
	"kun-galgame-api/internal/platform/topic/model"

	"gorm.io/gorm"
)

func truncateRunes(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen])
}

func topicPreview(title string) string {
	return truncateRunes(title, moemoepoint.TextPreviewLength)
}

func replyContentPreview(content string) string {
	return truncateRunes(content, moemoepoint.TextPreviewLength)
}

func replyPlainPreview(reply model.TopicReply) string {
	return content.PlainText(reply.Content, 500)
}

func dedupMessage(ctx context.Context, tx *gorm.DB, senderID, receiverID int, msgType, content, link string, ref msgModel.Ref) error {
	if senderID == receiverID || receiverID <= 0 {
		return nil
	}
	return msgRepo.InsertOnce(ctx, database.ConnOf(tx), &msgModel.Message{
		SenderID:   senderID,
		ReceiverID: receiverID,
		Type:       msgType,
		Content:    content,
		Link:       link,
		Status:     "unread",
		Ref:        ref,
	})
}

func notifyTopicLink(ctx context.Context, tx *gorm.DB, senderID, receiverID int, msgType, content string, topicID, replyFloor int, ref msgModel.Ref) error {
	return dedupMessage(ctx, tx, senderID, receiverID, msgType, content, msgService.BuildTopicLink(topicID, replyFloor, 0), ref)
}

func (x *Interactions) emitSolution(ctx context.Context, tx *gorm.DB, senderID, receiverID int, content string, reply *model.TopicReply) error {
	if x.notify == nil {
		return nil
	}
	return x.notify.Emit(ctx, database.ConnOf(tx), msgService.Spec{
		SenderID:   senderID,
		ReceiverID: receiverID,
		Kind:       msgService.NotifySolution,
		Content:    content,
		TopicID:    reply.TopicID,
		ReplyFloor: reply.Floor,
		Ref:        msgModel.ReplyRef(reply.ID, reply.TopicID),
	})
}
