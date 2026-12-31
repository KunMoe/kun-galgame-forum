// Package rating holds what the rating slice shows the rest of the forum.
package rating

import (
	"context"
	"fmt"

	"kun-galgame-api/internal/infrastructure/database"
	msgModel "kun-galgame-api/internal/platform/message/model"
	"kun-galgame-api/internal/platform/message/notify"
)

// NotifyLiked tells a rating's author that somebody liked it.
func NotifyLiked(ctx context.Context, conn database.Conn, senderID, receiverID int, content string, workID, ratingID int) error {
	if senderID == receiverID || receiverID <= 0 {
		return nil
	}
	return notify.SendOnce(ctx, conn, &msgModel.Message{
		SenderID: senderID, ReceiverID: receiverID,
		Type: string(notify.Liked), Content: content, Link: fmt.Sprintf("/galgame/%d", workID), Status: "unread",
		Ref: msgModel.RatingRef(ratingID, workID),
	})
}
