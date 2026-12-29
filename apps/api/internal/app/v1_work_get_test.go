package app

import (
	"encoding/json"
	"fmt"
	"kun-galgame-api/pkg/catalogclient"
	"net/http"
	"testing"
	"time"

	galgameapiv1 "kun-galgame-api/internal/platform/galgame/apiv1"
	"kun-galgame-api/pkg/problem"
)

func TestV1GetWorkStripsSexualTags(t *testing.T) {
	f := newWorkFix(t)
	resp, body := f.wk(t, http.MethodGet, g4WorkPath(g4WorkLive), "/works/{work_id}", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get %d %+v", resp.StatusCode, body)
	}
	tags, _ := body["tags"].([]any)
	for _, raw := range tags {
		tag, _ := raw.(map[string]any)
		if tag["is_sexual"] == true {
			t.Fatalf("default GET kept a sexual tag: %+v", tag)
		}
	}
	resp, nsfw := f.wk(t, http.MethodGet, g4WorkPath(g4WorkLive)+"?include_nsfw=true", "/works/{work_id}", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("nsfw %d %+v", resp.StatusCode, nsfw)
	}
	found := false
	for _, raw := range nsfw["tags"].([]any) {
		tag, _ := raw.(map[string]any)
		if tag["is_sexual"] == true {
			found = true
		}
	}
	if !found {
		t.Fatal("include_nsfw=true must show the adult tag")
	}
}

func TestV1GetWorkDropsUnrenderablePeople(t *testing.T) {
	f := newWorkFix(t)
	resp, body := f.wk(t, http.MethodGet, g4WorkPath(g4WorkLive), "/works/{work_id}", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get %d %+v", resp.StatusCode, body)
	}
	for _, raw := range body["contributors"].([]any) {
		c, _ := raw.(map[string]any)
		if strID(c["id"]) == idStr(g4UserGoneA) || strID(c["id"]) == idStr(g4UserGoneB) {
			t.Fatalf("unrenderable contributor present: %+v", c)
		}
	}
}

func TestV1GetWorkCreatorUnrenderableIsNull(t *testing.T) {
	f := newWorkFix(t)
	if err := f.db.Exec(`UPDATE galgame SET creator_user_id = ? WHERE id = ?`, g4UserGoneA, g4WorkLive).Error; err != nil {
		t.Fatal(err)
	}
	resp, body := f.wk(t, http.MethodGet, g4WorkPath(g4WorkLive), "/works/{work_id}", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get %d %+v", resp.StatusCode, body)
	}
	if body["creator"] != nil {
		t.Fatalf("creator %+v, want null", body["creator"])
	}
}

func TestV1GetWorkIncrementsViewWithoutTouchingUpdated(t *testing.T) {
	f := newWorkFix(t)
	var before time.Time
	if err := f.db.Raw(`SELECT updated FROM galgame WHERE id = ?`, g4WorkLive).Scan(&before).Error; err != nil {
		t.Fatal(err)
	}
	view := f.scalar(t, `SELECT view FROM galgame WHERE id = ?`, g4WorkLive)
	daily := `SELECT COALESCE(SUM(count), 0) FROM galgame_view_daily WHERE entity_id = ? AND day = CURRENT_DATE`
	today := f.scalar(t, daily, g4WorkLive)
	resp, body := f.wk(t, http.MethodGet, g4WorkPath(g4WorkLive), "/works/{work_id}", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get %d %+v", resp.StatusCode, body)
	}
	if asInt(body["view_count"]) != view+1 {
		t.Errorf("view_count %v want %d", body["view_count"], view+1)
	}
	var after time.Time
	if err := f.db.Raw(`SELECT updated FROM galgame WHERE id = ?`, g4WorkLive).Scan(&after).Error; err != nil {
		t.Fatal(err)
	}
	if !after.Equal(before) {
		t.Errorf("updated moved %s -> %s", before, after)
	}
	if got := f.scalar(t, daily, g4WorkLive); got != today+1 {
		t.Errorf("daily bucket %d want %d: the 7d/30d rankings read it", got, today+1)
	}
	if resp, body := f.wk(t, http.MethodGet, g4WorkPath(g4WorkNoLocal), "/works/{work_id}", "", nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("no-local get %d %+v", resp.StatusCode, body)
	}
	if got := f.scalar(t, daily, g4WorkNoLocal); got != 0 {
		t.Errorf("a work with no forum row got a daily bucket: %d", got)
	}
}

func TestV1GetWorkMakesNoUserTokenCalls(t *testing.T) {
	f := newWorkFix(t)
	f.user.covers = []catalogclient.CoverTally{{ID: 12, ImageHash: g4SafeHash, VoteCount: 3}}
	f.user.containing = map[int64]bool{g4WorkLive: true}
	f.user.play = &catalogclient.PlaytimeSelf{Minutes: 120}
	for i := range 2 {
		resp, body := f.wk(t, http.MethodGet, g4WorkPath(g4WorkLive), "/works/{work_id}", "sess-alice", nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("get %d: %d %+v", i, resp.StatusCode, body)
		}
		covers, _ := body["covers"].([]any)
		if len(covers) == 0 {
			t.Fatalf("no covers %+v", body["covers"])
		}
		c, _ := covers[0].(map[string]any)
		if asInt(c["vote_count"]) != 3 {
			t.Errorf("public tallies %+v", c)
		}
		if _, ok := c["viewer"]; ok {
			t.Errorf("a cover still carries the reader's vote: %+v", c)
		}
		viewer, _ := body["viewer"].(map[string]any)
		for _, gone := range []string{"has_favorited", "playtime"} {
			if _, ok := viewer[gone]; ok {
				t.Errorf("Work.viewer still carries %s: %+v", gone, viewer)
			}
		}
		if _, ok := viewer["has_liked"]; !ok {
			t.Errorf("Work.viewer lost has_liked: %+v", viewer)
		}
	}
	if f.user.tokenCalls != 0 {
		t.Errorf("GET /works/{id} read catalog with the reader's token %d times; the reader's state is on /me/works", f.user.tokenCalls)
	}
	if f.user.talliesReads != 1 {
		t.Errorf("tallies read %d times for two views, want 1 (cached)", f.user.talliesReads)
	}
}

func TestV1GetWorkCoverSexual(t *testing.T) {
	f := newWorkFix(t)
	resp, body := f.wk(t, http.MethodGet, g4WorkPath(g4WorkLive), "/works/{work_id}", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get %d %+v", resp.StatusCode, body)
	}
	cover, _ := body["cover"].(map[string]any)
	if cover == nil || cover["sexual"] != nil {
		t.Errorf("unjudged portrait sexual %+v", cover)
	}
	covers, _ := body["covers"].([]any)
	if len(covers) != 1 || strID(covers[0].(map[string]any)["id"]) != "12" {
		t.Fatalf("an SFW read kept a cover not graded safe: %v", body["covers"])
	}
	img, _ := covers[0].(map[string]any)["image"].(map[string]any)
	if img["sexual"] != "safe" {
		t.Errorf("judged-0 cover sexual %+v", img)
	}

	resp, nsfw := f.wk(t, http.MethodGet, g4WorkPath(g4WorkLive)+"?include_nsfw=true", "/works/{work_id}", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("include_nsfw get %d %+v", resp.StatusCode, nsfw)
	}
	all, _ := nsfw["covers"].([]any)
	if len(all) != 2 {
		t.Fatalf("include_nsfw covers %v", nsfw["covers"])
	}
	if first, _ := all[0].(map[string]any)["image"].(map[string]any); first == nil || first["sexual"] != nil {
		t.Errorf("unjudged cover sexual %+v", first)
	}
	if cover["sexual"] != nil && asJSONType(cover["sexual"]) != asJSONType(img["sexual"]) {
		t.Errorf("Work.cover.sexual %+v vs portrait slot", cover["sexual"])
	}
}

func TestV1GetWorkMergedDeletedAndMissing(t *testing.T) {
	f := newWorkFix(t)
	resp, body := f.wk(t, http.MethodGet, g4WorkPath(g4WorkMerged), "/works/{work_id}", "", nil)
	wantCode(t, resp, body, http.StatusNotFound, problem.CodeEntityMerged)
	if body["object"] != "work" || strID(body["current_id"]) != idStr(g4WorkLive) {
		t.Errorf("merged %+v", body)
	}
	resp, body = f.wk(t, http.MethodGet, g4WorkPath(g4WorkDeleted), "/works/{work_id}", "", nil)
	wantCode(t, resp, body, http.StatusGone, problem.CodeEntityDeleted)
	if body["object"] != "work" || body["deleted_reason"] != "spam_or_test" || body["deleted_at"] != "2026-10-21T08:30:00Z" {
		t.Errorf("deleted %+v", body)
	}
	resp, body = f.wk(t, http.MethodGet, g4WorkPath(g4WorkUnknown), "/works/{work_id}", "", nil)
	wantCode(t, resp, body, http.StatusNotFound, problem.CodeNotFound)
	resp, body = f.wk(t, http.MethodGet, g4WorkPath(g4WorkHidden), "/works/{work_id}", "", nil)
	wantCode(t, resp, body, http.StatusNotFound, problem.CodeNotFound)
	resp, body = f.wk(t, http.MethodGet, g4WorkPath(g4WorkNoLocal), "/works/{work_id}", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("no local %d %+v", resp.StatusCode, body)
	}
}

func TestV1WorkRefIsSubsetOfWork(t *testing.T) {
	f := newWorkFix(t)
	row := f.cat.rows[g4WorkLive]
	ref := galgameapiv1.WorkRefOf(t.Context(), &row, geCDN)
	refRaw, err := json.Marshal(ref)
	if err != nil {
		t.Fatal(err)
	}
	var refMap map[string]any
	if err := json.Unmarshal(refRaw, &refMap); err != nil {
		t.Fatal(err)
	}
	resp, body := f.wk(t, http.MethodGet, g4WorkPath(g4WorkLive), "/works/{work_id}", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get %d %+v", resp.StatusCode, body)
	}
	for k, v := range refMap {
		got, ok := body[k]
		if !ok {
			t.Errorf("Work missing WorkRef key %s", k)
			continue
		}
		if asJSONType(got) != asJSONType(v) {
			t.Errorf("Work[%s] type %s, WorkRef type %s", k, asJSONType(got), asJSONType(v))
		}
	}
}

func TestV1GetWorkKeepsCatalogsWiderVocabularies(t *testing.T) {
	f := newWorkFix(t)
	resp, body := f.wk(t, http.MethodGet, g4WorkPath(g4WorkLive), "/works/{work_id}", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get %d %+v", resp.StatusCode, body)
	}
	kinds := map[string]string{}
	roster, _ := body["roster"].([]any)
	for _, r := range roster {
		c, _ := r.(map[string]any)
		kinds[fmt.Sprint(c["id"])] = fmt.Sprint(c["character_kind"])
	}
	if kinds["7001"] != "main" || kinds["7002"] != "unknown" {
		t.Errorf("roster kinds %v: catalog's roster_role includes unknown (5%% of prod rows) and those characters must stay", kinds)
	}
	aliases, _ := body["aliases"].([]any)
	found := false
	for _, a := range aliases {
		found = found || a == g4LongCJKTitle
	}
	if !found {
		t.Errorf("a 300-character CJK alias (900 bytes) was dropped: %v", aliases)
	}

	resp, body = f.wk(t, http.MethodGet, g4WorkPath(g4WorkNoOwner), "/works/{work_id}", "", nil)
	if resp.StatusCode != http.StatusOK || body["content_rating"] != "sensitive" {
		t.Errorf("sensitive work: %d content_rating=%v", resp.StatusCode, body["content_rating"])
	}
}

func TestV1GetWorkSaysWhenItsResourcesAreHostedElsewhere(t *testing.T) {
	f := newWorkFix(t)
	_, body := f.wk(t, http.MethodGet, g4WorkPath(g4WorkLive), "/works/{work_id}", "", nil)
	if body["is_resource_hosted_elsewhere"] != false {
		t.Fatalf("a Japanese-original work reads is_resource_hosted_elsewhere = %v", body["is_resource_hosted_elsewhere"])
	}
	for olang, want := range map[string]bool{"en": true, "ko": true, "zh-Hans": false, "zh": false, "ZH-Hant": false} {
		f.cat.details[g4WorkLive].OLang = olang
		_, body = f.wk(t, http.MethodGet, g4WorkPath(g4WorkLive), "/works/{work_id}", "", nil)
		if body["is_resource_hosted_elsewhere"] != want {
			t.Errorf("olang %q: is_resource_hosted_elsewhere = %v, want %v", olang, body["is_resource_hosted_elsewhere"], want)
		}
	}

	f.cat.details[g4WorkLive].OLang = "ja"
	decodeInto(t, doujinGameJSON, f.cat.details[g4WorkLive])
	_, body = f.wk(t, http.MethodGet, g4WorkPath(g4WorkLive), "/works/{work_id}", "", nil)
	if body["is_resource_hosted_elsewhere"] != true {
		t.Errorf("a doujin RPG with no VNDB entry reads is_resource_hosted_elsewhere = %v", body["is_resource_hosted_elsewhere"])
	}
}
