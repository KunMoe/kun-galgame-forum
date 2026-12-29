package service

import (
	"context"

	"kun-galgame-api/internal/infrastructure/markdown"
	msgModel "kun-galgame-api/internal/platform/message/model"
	"kun-galgame-api/internal/platform/message/notify"
	"kun-galgame-api/internal/platform/moemoepoint"
	"kun-galgame-api/internal/platform/topic/repository"
)

type InteractionHelpers struct{}

func (InteractionHelpers) CreateTopicMessageWithContent(ctx context.Context,
	tx *repository.Tx,
	senderID, receiverID int,
	msgType, content string,
	topicID, replyFloor, commentID int,
	ref msgModel.Ref,
) error {
	if senderID == receiverID || receiverID <= 0 {
		return nil
	}
	return notify.SendOnce(ctx, tx.Conn(), &msgModel.Message{
		SenderID:   senderID,
		ReceiverID: receiverID,
		Type:       msgType,
		Content:    content,
		Link:       notify.BuildTopicLink(topicID, replyFloor, commentID),
		Status:     "unread",
		Ref:        ref,
	})
}

// CreateReplyMessage always adds a row: every reply is worth its own notice.
func (InteractionHelpers) CreateReplyMessage(ctx context.Context,
	tx *repository.Tx,
	senderID, receiverID int,
	msgType, content string,
	topicID, replyFloor, commentID int,
	ref msgModel.Ref,
) error {
	if senderID == receiverID || receiverID <= 0 {
		return nil
	}
	return notify.Send(ctx, tx.Conn(), &msgModel.Message{
		SenderID:   senderID,
		ReceiverID: receiverID,
		Type:       msgType,
		Content:    content,
		Link:       notify.BuildTopicLink(topicID, replyFloor, commentID),
		Status:     "unread",
		Ref:        ref,
	})
}

func (h InteractionHelpers) NotifyMentionsLimited(ctx context.Context, tx *repository.Tx, senderID, topicID, replyFloor, commentID int, ref msgModel.Ref, content string, limit int, muted map[int]bool) error {
	preview := truncate(markdown.StripReferenceTokens(content), moemoepoint.TextPreviewLength)
	for _, uid := range MentionedIDs(content, limit) {
		if muted[uid] {
			continue
		}
		if err := h.CreateTopicMessageWithContent(ctx, tx, senderID, uid, "mentioned", preview, topicID, replyFloor, commentID, ref); err != nil {
			return err
		}
	}
	return nil
}

func MentionedIDs(content string, limit int) []int {
	ids := markdown.ExtractMentionIDs(content)
	if limit > 0 && len(ids) > limit {
		ids = ids[:limit]
	}
	return ids
}

func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen])
}
