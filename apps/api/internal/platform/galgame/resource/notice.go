// Package resource holds the download resource rules that are not wire format.
package resource

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	msgModel "kun-galgame-api/internal/platform/message/model"
	msgRepo "kun-galgame-api/internal/platform/message/repository"
	"kun-galgame-api/internal/platform/moemoepoint"
)

const noticeNameLimit = 40

var noticeZone = time.FixedZone("CST", 8*60*60)

func UnnamedWork(workID int) string { return "作品 " + strconv.Itoa(workID) }

// RemovalNotice tells an uploader that staff deleted their resource.
func RemovalNotice(workName string, publishedAt time.Time, reason *string) string {
	name := []rune(strings.TrimSpace(workName))
	if len(name) > noticeNameLimit {
		name = append(name[:noticeNameLimit-1], '…')
	}
	notice := fmt.Sprintf("您于 %s 在《%s》发布的资源已被管理员删除，发布时获得的 %d 萌萌点已扣回。",
		publishedAt.In(noticeZone).Format("2006-01-02"), string(name), moemoepoint.RewardCreateResource)
	if reason != nil {
		notice += "原因：" + *reason
	}
	return notice
}

// Notify tells a resource's uploader what happened to it.
func Notify(ctx context.Context, conn database.Conn, senderID, receiverID int, msgType, content string, workID, resourceID int) error {
	if senderID == receiverID || receiverID <= 0 {
		return nil
	}
	return msgRepo.InsertOnce(ctx, conn, &msgModel.Message{
		SenderID: senderID, ReceiverID: receiverID,
		Type: msgType, Content: content, Link: "/galgame/" + strconv.Itoa(workID),
		Ref: msgModel.ResourceRef(resourceID, workID),
	})
}
