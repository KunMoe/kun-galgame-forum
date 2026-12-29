// Package resource holds the download resource rules that are not wire format.
package resource

import (
	"fmt"
	"strconv"
	"strings"
	"time"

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
