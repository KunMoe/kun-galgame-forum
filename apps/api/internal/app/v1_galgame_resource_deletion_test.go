package app

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"kun-galgame-api/pkg/problem"
)

func TestV1DeleteGalgameResourceByStaffIsRecordedAndTellsTheUploader(t *testing.T) {
	f := newResourceFix(t, nil)

	resp, got := f.rs(t, http.MethodDelete,
		"/api/v1/galgame-resources/"+idStr(g3ResMain)+"?reason="+url.QueryEscape("  应版权方要求  "),
		"/galgame-resources/{resource_id}", "sess-staff", "", nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("staff delete %d %+v", resp.StatusCode, got)
	}

	var rec struct {
		UploaderID int
		ActorID    int
		WorkID     int
		Reason     *string
		Note       string
		Links      string
	}
	if err := f.db.Raw(`SELECT uploader_id, actor_id, work_id, reason, snapshot->>'note' AS note, snapshot->>'links' AS links
		FROM galgame_resource_deletion WHERE resource_id = ?`, g3ResMain).Scan(&rec).Error; err != nil {
		t.Fatal(err)
	}
	if rec.UploaderID != w3UserAlice || rec.ActorID != w3UserStaff || rec.WorkID != g3WorkSFW {
		t.Errorf("record %+v", rec)
	}
	if rec.Reason == nil || *rec.Reason != "应版权方要求" {
		t.Errorf("reason %v, want the trimmed reason", rec.Reason)
	}
	if rec.Note != "A **note**" || !strings.Contains(rec.Links, g3SecretURL) || !strings.Contains(rec.Links, g3OtherURL) {
		t.Errorf("snapshot lost the row: note %q links %s", rec.Note, rec.Links)
	}

	var msg struct {
		SenderID int
		Type     string
		Content  string
		Link     string
	}
	if err := f.db.Raw(`SELECT sender_id, type, content, link FROM message
		WHERE receiver_id = ? AND subject_kind = 'resource' AND subject_id = ?`, w3UserAlice, g3ResMain).Scan(&msg).Error; err != nil {
		t.Fatal(err)
	}
	if msg.Type != "resource-removed" || msg.SenderID != 0 || msg.Link != "/galgame/"+idStr(g3WorkSFW) {
		t.Errorf("notice row %+v", msg)
	}
	for _, want := range []string{"2026-09-01", "AlphaRes", "3 萌萌点", "原因：应版权方要求"} {
		if !strings.Contains(msg.Content, want) {
			t.Errorf("notice %q lacks %q", msg.Content, want)
		}
	}

	resp, got = f.rs(t, http.MethodGet, "/api/v1/me/notifications?limit=50", "/me/notifications", "sess-alice", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("notifications %d %+v", resp.StatusCode, got)
	}
	var removed map[string]any
	items, _ := got["items"].([]any)
	for _, it := range items {
		if m, _ := it.(map[string]any); m["notification_type"] == "resource_removed" {
			removed = m
		}
	}
	actor, _ := removed["actor"].(map[string]any)
	if removed == nil || actor["id"] != "0" || actor["name"] != nil {
		t.Errorf("the notice must not name who deleted the resource: %+v", removed)
	}
}

func TestV1DeleteOwnGalgameResourceIsRecordedWithoutNotice(t *testing.T) {
	f := newResourceFix(t, nil)
	resp, got := f.rs(t, http.MethodDelete, "/api/v1/galgame-resources/"+idStr(g3ResCount0),
		"/galgame-resources/{resource_id}", "sess-other", "", nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("own delete %d %+v", resp.StatusCode, got)
	}
	if n := f.scalar(t, `SELECT count(*) FROM galgame_resource_deletion
		WHERE resource_id = ? AND uploader_id = ? AND actor_id = ? AND reason IS NULL`, g3ResCount0, w3UserOther, w3UserOther); n != 1 {
		t.Errorf("own deletion records %d, want 1", n)
	}
	if n := f.scalar(t, `SELECT count(*) FROM message WHERE subject_kind = 'resource' AND subject_id = ?`, g3ResCount0); n != 0 {
		t.Errorf("deleting one's own resource sent %d notices", n)
	}
}

func TestV1DeleteGalgameResourceReasonIsCapped(t *testing.T) {
	f := newResourceFix(t, nil)
	resp, got := f.rs(t, http.MethodDelete,
		"/api/v1/galgame-resources/"+idStr(g3ResExpired)+"?reason="+url.QueryEscape(strings.Repeat("因", 141)),
		"/galgame-resources/{resource_id}", "sess-staff", "", nil)
	wantCode(t, resp, got, http.StatusBadRequest, problem.CodeInvalidParameter)
	if n := f.scalar(t, `SELECT count(*) FROM galgame_resource WHERE id = ?`, g3ResExpired); n != 1 {
		t.Error("a refused delete removed the resource")
	}

	resp, got = f.rs(t, http.MethodDelete,
		"/api/v1/galgame-resources/"+idStr(g3ResExpired)+"?reason="+url.QueryEscape(strings.Repeat("因", 140)),
		"/galgame-resources/{resource_id}", "sess-staff", "", nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete with a 140-character reason %d %+v", resp.StatusCode, got)
	}
	if n := f.scalar(t, `SELECT count(*) FROM message WHERE subject_kind = 'resource' AND subject_id = ? AND content LIKE ?`,
		g3ResExpired, "%原因："+strings.Repeat("因", 140)); n != 1 {
		t.Error("the notice does not carry the whole 140-character reason")
	}
}

func TestV1ListGalgameResourceDeletions(t *testing.T) {
	f := newResourceFix(t, nil)
	f.putSession(t, "sess-admin", w3UserStaff, "user", "admin")
	for _, d := range []struct {
		id              int
		session, reason string
	}{
		{g3ResMain, "sess-staff", "重复资源"},
		{g3ResCount0, "sess-other", ""},
	} {
		raw := "/api/v1/galgame-resources/" + idStr(d.id)
		if d.reason != "" {
			raw += "?reason=" + url.QueryEscape(d.reason)
		}
		if resp, got := f.rs(t, http.MethodDelete, raw, "/galgame-resources/{resource_id}", d.session, "", nil); resp.StatusCode != http.StatusNoContent {
			t.Fatalf("delete %d: %d %+v", d.id, resp.StatusCode, got)
		}
	}

	const path = "/admin/galgame-resource-deletions"
	resp, got := f.rs(t, http.MethodGet, "/api/v1"+path, path, "sess-staff", "", nil)
	wantCode(t, resp, got, http.StatusForbidden, problem.CodePermissionRequired)

	resp, got = f.rs(t, http.MethodGet, "/api/v1"+path+"?uploader_id="+idStr(w3UserAlice), path, "sess-admin", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list %d %+v", resp.StatusCode, got)
	}
	items, _ := got["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("alice's deletions %d, want 1: %+v", len(items), got)
	}
	item, _ := items[0].(map[string]any)
	actor, _ := item["actor"].(map[string]any)
	uploader, _ := item["uploader"].(map[string]any)
	work, _ := item["work"].(map[string]any)
	urls, _ := item["download_urls"].([]any)
	if item["resource_id"] != idStr(g3ResMain) || actor["id"] != idStr(w3UserStaff) || uploader["id"] != idStr(w3UserAlice) ||
		item["deletion_reason"] != "重复资源" || item["title"] != "Main pack" || item["resource_type"] != "game" ||
		len(urls) != 2 || work["id"] != idStr(g3WorkSFW) {
		t.Errorf("deletion %+v", item)
	}

	resp, got = f.rs(t, http.MethodGet, "/api/v1"+path+"?work_id="+idStr(g3WorkCount0), path, "sess-admin", "", nil)
	items, _ = got["items"].([]any)
	if resp.StatusCode != http.StatusOK || len(items) != 1 {
		t.Fatalf("work filter %d %+v", resp.StatusCode, got)
	}
	item, _ = items[0].(map[string]any)
	actor, _ = item["actor"].(map[string]any)
	uploader, _ = item["uploader"].(map[string]any)
	if actor["id"] != idStr(w3UserOther) || uploader["id"] != idStr(w3UserOther) || item["deletion_reason"] != nil {
		t.Errorf("own deletion %+v", item)
	}
}
