package kernel

import (
	"context"
	"strconv"

	"kun-galgame-api/internal/infrastructure/database"
	msgModel "kun-galgame-api/internal/platform/message/model"
	"kun-galgame-api/internal/platform/message/notify"
)

// NotifyWork tells a work's submitter what a reader did with it.
func NotifyWork(ctx context.Context, conn database.Conn, msgType string, senderID, receiverID int, content string, workID int) error {
	if senderID == receiverID || receiverID <= 0 {
		return nil
	}
	return notify.SendOnce(ctx, conn, &msgModel.Message{
		SenderID: senderID, ReceiverID: receiverID,
		Type: msgType, Content: content, Link: "/galgame/" + strconv.Itoa(workID),
		Ref: msgModel.WorkRef(workID),
	})
}
