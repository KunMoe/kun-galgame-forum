package resource

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestRemovalNoticeFitsTheMessageColumn(t *testing.T) {
	reason := strings.Repeat("因", 140)
	got := RemovalNotice(strings.Repeat("名", 60), time.Date(2026, 11, 2, 20, 0, 0, 0, time.UTC), &reason)
	if n := utf8.RuneCountInString(got); n > 233 {
		t.Errorf("notice is %d characters; message.content is varchar(233)", n)
	}
	if !strings.Contains(got, "2026-11-03") {
		t.Errorf("notice %q does not date the upload in Asia/Shanghai", got)
	}
	if !strings.HasSuffix(got, "原因："+reason) {
		t.Errorf("notice %q cut the reason", got)
	}
}

func TestRemovalNoticeWithoutReason(t *testing.T) {
	got := RemovalNotice("红楼梦", time.Date(2026, 11, 3, 4, 13, 0, 0, time.UTC), nil)
	want := "您于 2026-11-03 在《红楼梦》发布的资源已被管理员删除，发布时获得的 3 萌萌点已扣回。"
	if got != want {
		t.Errorf("notice %q, want %q", got, want)
	}
}
