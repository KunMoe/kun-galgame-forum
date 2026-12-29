package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"kun-galgame-api/internal/infrastructure/database/testdb"
	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/content"
	trustapiv1 "kun-galgame-api/internal/platform/trust/apiv1"
	userapiv1 "kun-galgame-api/internal/platform/user/apiv1"
	"kun-galgame-api/pkg/communityclient"
)

type tsProfiles struct{}

func (tsProfiles) ModerationProfile(_ context.Context, id int) (*userapiv1.UserProfile, bool, error) {
	if id != tsUserBanned {
		return nil, false, nil
	}
	name, bio := "banned", "bio"
	return &userapiv1.UserProfile{
		Object: "user", ID: repr.ID(id), Name: &name, Bio: &bio, Roles: []userapiv1.UserRole{},
		CreatedAt: repr.Timestamp(tsTime(1)), Moemoepoint: 7, Counts: userapiv1.UserCounts{ReplyCount: 3},
	}, false, nil
}

func TestV1ReviewItemSubject(t *testing.T) {
	f := newTrustFix(t)
	f.app.TrustV1.WithSubjects(trustapiv1.Subjects{
		"forum_topic": func(_ context.Context, id int) (trustapiv1.Subject, error) {
			switch id {
			case 9001:
				return trustapiv1.Subject{
					Hidden: true, Title: "3 楼", Markdown: "hello **world**", Path: "/topic/7?reply=3",
					ParentTitle: "the topic", ParentPath: "/topic/7", AuthorID: tsUserBanned, CreatedAt: tsTime(2),
				}, nil
			case 9002:
				return trustapiv1.Subject{}, trustapiv1.ErrSubjectGone
			}
			return trustapiv1.Subject{}, errors.New("database down")
		},
	}, tsProfiles{}, &content.Converter{SiteBase: httpapi.SiteOrigin})

	resp, body := f.reviewItem(t, "sess-mod", "9001")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%d %+v", resp.StatusCode, body)
	}
	subject, _ := body["subject"].(map[string]any)
	doc, _ := subject["content"].(map[string]any)
	blocks, _ := doc["children"].([]any)
	if subject["object"] != "review_subject" || subject["state"] != "hidden" || subject["title"] != "3 楼" ||
		subject["page_path"] != "/topic/7?reply=3" || subject["parent_title"] != "the topic" || subject["parent_path"] != "/topic/7" ||
		subject["authored_at"] == nil || len(blocks) != 1 {
		t.Errorf("a hidden subject is still shown to the reviewer: %+v", subject)
	}
	author, _ := body["subject_author"].(map[string]any)
	profile, _ := author["profile"].(map[string]any)
	if author["object"] != "review_author" || author["is_account_active"] != false ||
		profile["id"] != fmt.Sprint(tsUserBanned) || profile["name"] != "banned" {
		t.Errorf("a banned author keeps a profile for the reviewer: %+v", author)
	}

	resp, body = f.reviewItem(t, "sess-mod", "9002")
	subject, _ = body["subject"].(map[string]any)
	doc, _ = subject["content"].(map[string]any)
	blocks, _ = doc["children"].([]any)
	if resp.StatusCode != http.StatusOK || subject["state"] != "gone" || subject["title"] != "" ||
		subject["page_path"] != nil || blocks == nil || len(blocks) != 0 || body["subject_author"] != nil {
		t.Errorf("a gone subject says so and carries nothing else: %d %+v", resp.StatusCode, body)
	}

	resp, body = f.reviewItem(t, "sess-mod", "9003")
	if resp.StatusCode != http.StatusOK || body["subject"] != nil || body["subject_author"] != nil {
		t.Errorf("a subject that cannot be read leaves the item readable: %d %+v", resp.StatusCode, body)
	}
}

func TestV1ReviewInboxPreviews(t *testing.T) {
	f := newTrustFix(t)
	f.app.TrustV1.WithSubjects(trustapiv1.Subjects{
		"forum_topic": func(_ context.Context, id int) (trustapiv1.Subject, error) {
			switch id {
			case 9001:
				return trustapiv1.Subject{
					Hidden: true, Title: "the title", Markdown: "hello **world** " + strings.Repeat("长", 300),
					ParentTitle: "the parent", AuthorID: tsUserPlain,
				}, nil
			case 9002:
				return trustapiv1.Subject{}, trustapiv1.ErrSubjectGone
			case 9003:
				return trustapiv1.Subject{Markdown: "gone author", AuthorID: 940000099}, nil
			}
			return trustapiv1.Subject{}, errors.New("database down")
		},
	}, tsProfiles{}, nil)

	resp, body := f.inbox(t, "sess-mod", url.Values{"limit": {"100"}})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%d %+v", resp.StatusCode, body)
	}
	byID := map[string]map[string]any{}
	items, _ := body["items"].([]any)
	for _, it := range items {
		m, _ := it.(map[string]any)
		byID[strID(m["id"])] = m
	}
	preview, _ := byID["9001"]["subject_preview"].(map[string]any)
	creator, _ := preview["creator"].(map[string]any)
	excerpt, _ := preview["excerpt"].(string)
	if preview["object"] != "review_preview" || preview["state"] != "hidden" || preview["title"] != "the title" ||
		preview["parent_title"] != "the parent" || !strings.HasPrefix(excerpt, "hello world") ||
		len([]rune(excerpt)) > 200 || creator["name"] != "plain" {
		t.Errorf("an inbox row shows what the content says and who wrote it: %+v", preview)
	}
	gone, _ := byID["9002"]["subject_preview"].(map[string]any)
	if gone["state"] != "gone" || gone["excerpt"] != "" || gone["creator"] != nil {
		t.Errorf("a gone subject previews as gone and nothing else: %+v", gone)
	}
	deleted, _ := byID["9003"]["subject_preview"].(map[string]any)
	ghost, _ := deleted["creator"].(map[string]any)
	if ghost["id"] != "940000099" || ghost["name"] != nil {
		t.Errorf("an author the account service no longer knows is a deleted account: %+v", deleted)
	}
	if byID["9004"]["subject_preview"] != nil {
		t.Errorf("a subject that cannot be read has no preview: %+v", byID["9004"])
	}
}

func TestV1ReviewItemThread(t *testing.T) {
	f := newTrustFix(t)
	f.app.TrustV1.WithSubjects(trustapiv1.Subjects{
		"forum_topic": func(_ context.Context, id int) (trustapiv1.Subject, error) {
			return trustapiv1.Subject{Markdown: "the reported comment", AuthorID: tsUserBanned}, nil
		},
	}, tsProfiles{}, &content.Converter{SiteBase: httpapi.SiteOrigin}).WithThreads(trustapiv1.Threads{
		"forum_topic": func(_ context.Context, id int) ([]trustapiv1.ThreadPost, error) {
			if id != 9001 {
				return nil, trustapiv1.ErrSubjectGone
			}
			return []trustapiv1.ThreadPost{
				{Role: "topic", Title: "the topic", Markdown: "opening **post**", Path: "/topic/7", AuthorID: tsUserPlain, CreatedAt: tsTime(1)},
				{Role: "reply", Hidden: true, Floor: 4, Markdown: "the reply", Path: "/topic/7?reply=4", AuthorID: tsReporterA},
				{Role: "parent_comment", Deleted: true, AuthorID: 940000099},
			}, nil
		},
	})

	resp, body := f.reviewItem(t, "sess-mod", "9001")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%d %+v", resp.StatusCode, body)
	}
	subject, _ := body["subject"].(map[string]any)
	thread, _ := subject["thread"].([]any)
	if len(thread) != 3 {
		t.Fatalf("the thread carries every post around the content, outermost first: %+v", subject["thread"])
	}
	topic, _ := thread[0].(map[string]any)
	topicAuthor, _ := topic["author"].(map[string]any)
	topicDoc, _ := topic["content"].(map[string]any)
	topicBlocks, _ := topicDoc["children"].([]any)
	if topic["object"] != "review_thread_post" || topic["thread_role"] != "topic" || topic["title"] != "the topic" ||
		topic["state"] != "visible" || topic["post_floor"] != nil || topic["page_path"] != "/topic/7" ||
		topic["authored_at"] == nil || topicAuthor["name"] != "plain" || len(topicBlocks) != 1 {
		t.Errorf("topic post %+v", topic)
	}
	reply, _ := thread[1].(map[string]any)
	if reply["thread_role"] != "reply" || reply["state"] != "hidden" || asInt(reply["post_floor"]) != 4 || reply["authored_at"] != nil {
		t.Errorf("reply post %+v", reply)
	}
	parent, _ := thread[2].(map[string]any)
	parentAuthor, _ := parent["author"].(map[string]any)
	parentDoc, _ := parent["content"].(map[string]any)
	parentBlocks, _ := parentDoc["children"].([]any)
	if parent["state"] != "deleted" || parentAuthor["id"] != "940000099" || parentBlocks == nil || len(parentBlocks) != 0 {
		t.Errorf("an empty post is an empty document by a deleted account: %+v", parent)
	}
	preview, _ := body["subject_preview"].(map[string]any)
	if preview["excerpt"] != "the reported comment" {
		t.Errorf("the detail previews its subject like the inbox does: %+v", preview)
	}

	resp, body = f.reviewItem(t, "sess-mod", "9002")
	subject, _ = body["subject"].(map[string]any)
	if thread, ok := subject["thread"].([]any); resp.StatusCode != http.StatusOK || !ok || len(thread) != 0 {
		t.Errorf("content with nothing around it has an empty thread: %d %+v", resp.StatusCode, subject)
	}
}

func TestTrustSubjectsReadHiddenContent(t *testing.T) {
	db := testdb.Open(t)
	const topicID, replyID, commentID, author = 958100001, 958100002, 958100003, 958100009
	cleanup := func() {
		_ = db.Exec(`DELETE FROM topic_comment WHERE id BETWEEN 958100001 AND 958100999`).Error
		_ = db.Exec(`DELETE FROM topic_reply WHERE id BETWEEN 958100001 AND 958100999`).Error
		_ = db.Exec(`DELETE FROM topic WHERE id BETWEEN 958100001 AND 958100999`).Error
	}
	cleanup()
	t.Cleanup(cleanup)
	at := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO topic (
			id, title, content, view, status, category, status_update_time, created, updated,
			user_id, is_nsfw, access_scope, cover_images, like_count, dislike_count, reply_count, comment_count,
			favorite_count, upvote_count, view_7d, view_30d, hidden_by, last_reply_floor
		) VALUES (?, 'hidden topic', 'topic body', 0, 1, 'galgame', ?, ?, ?, ?, false, 'public', '', 0, 0, 0, 0, 0, 0, 0, 0, 'trust', 0)`,
			[]any{topicID, at, at, at, author}},
		{`INSERT INTO topic_reply (id, content, floor, user_id, topic_id, status, like_count, created, updated)
			VALUES (?, 'reply body', 4, ?, ?, 1, 0, ?, ?)`, []any{replyID, author, topicID, at, at}},
		{`INSERT INTO topic_comment (id, content, topic_id, topic_reply_id, user_id, target_user_id, status, created, updated)
			VALUES (?, 'comment body', ?, ?, ?, ?, 1, ?, ?)`, []any{commentID, topicID, replyID, author, author, at, at}},
	} {
		if err := db.Exec(q.sql, q.args...).Error; err != nil {
			t.Fatalf("seed: %v", err)
		}
	}

	subjects := (&App{DB: db}).trustSubjects()
	ctx := context.Background()
	for _, c := range []struct {
		kind string
		id   int
		want trustapiv1.Subject
	}{
		{"forum_topic", topicID, trustapiv1.Subject{Hidden: true, Title: "hidden topic", Markdown: "topic body", Path: "/topic/958100001"}},
		{"forum_reply", replyID, trustapiv1.Subject{Hidden: true, Title: "4 楼", Markdown: "reply body", Path: "/topic/958100001?reply=4",
			ParentTitle: "hidden topic", ParentPath: "/topic/958100001"}},
		{"forum_comment", commentID, trustapiv1.Subject{Hidden: true, Markdown: "comment body", Path: "/topic/958100001?comment=958100003",
			ParentTitle: "hidden topic", ParentPath: "/topic/958100001"}},
	} {
		got, err := subjects[c.kind](ctx, c.id)
		if err != nil {
			t.Fatalf("%s: %v", c.kind, err)
		}
		c.want.AuthorID, c.want.CreatedAt = author, at
		if !got.CreatedAt.Equal(at) {
			t.Errorf("%s created %v", c.kind, got.CreatedAt)
		}
		got.CreatedAt = at
		if got != c.want {
			t.Errorf("%s: a hidden row is read for the reviewer\n got %+v\nwant %+v", c.kind, got, c.want)
		}
	}
	for _, kind := range []string{"forum_topic", "forum_reply", "forum_comment"} {
		if _, err := subjects[kind](ctx, 958100999); !errors.Is(err, trustapiv1.ErrSubjectGone) {
			t.Errorf("%s: a missing row is gone, got %v", kind, err)
		}
	}
}

func TestV1CreateReportNamesAuthor(t *testing.T) {
	f := newTrustFix(t)
	f.app.TrustV1.WithSubjects(trustapiv1.Subjects{
		"forum_topic": func(_ context.Context, id int) (trustapiv1.Subject, error) {
			switch id {
			case 4121:
				return trustapiv1.Subject{Hidden: true, AuthorID: tsUserBanned}, nil
			case 4122:
				return trustapiv1.Subject{}, trustapiv1.ErrSubjectGone
			}
			return trustapiv1.Subject{}, errors.New("database down")
		},
	}, tsProfiles{}, nil)

	for _, id := range []string{"4121", "4122", "4123"} {
		resp, body := f.call(t, http.MethodPost, "/api/v1/reports", "/reports", "sess-plain", nil, reportBody(map[string]any{"subject_id": id}))
		if resp.StatusCode != http.StatusNoContent {
			t.Fatalf("%s: %d %+v", id, resp.StatusCode, body)
		}
	}
	got := f.trust.submissions()
	if got[0].AuthorID == nil || *got[0].AuthorID != tsUserBanned {
		t.Errorf("a report names the author the forum reads: %+v", got[0])
	}
	if got[1].AuthorID != nil || got[2].AuthorID != nil {
		t.Errorf("an author the forum cannot read is left out: %+v %+v", got[1], got[2])
	}
}

func TestV1ReviewAuthorHistory(t *testing.T) {
	f := newTrustFix(t)
	f.app.TrustV1.WithSubjects(trustapiv1.Subjects{
		"forum_topic": func(_ context.Context, id int) (trustapiv1.Subject, error) {
			if id == 9001 {
				return trustapiv1.Subject{Markdown: "x", AuthorID: tsUserBanned}, nil
			}
			return trustapiv1.Subject{}, trustapiv1.ErrSubjectGone
		},
	}, tsProfiles{}, &content.Converter{SiteBase: httpapi.SiteOrigin})
	banned := int64(tsUserBanned)
	f.trust.mu.Lock()
	// 9010 is actioned, 9011 and 9012 dismissed, 9014 dismissed on another site.
	for _, id := range []int64{9001, 9010, 9011, 9012, 9014} {
		f.trust.find(id).SubjectAuthorID = &banned
	}
	f.trust.mu.Unlock()

	resp, body := f.reviewItem(t, "sess-mod", "9001")
	author, _ := body["subject_author"].(map[string]any)
	if resp.StatusCode != http.StatusOK || asInt(author["past_actioned_count"]) != 1 || asInt(author["past_dismissed_count"]) != 2 {
		t.Errorf("an open item counts every decided item of its author on this site: %d %+v", resp.StatusCode, author)
	}
	for _, c := range f.trust.callsMatching("GET /api/v1/admin/trust/review-items?") {
		if !strings.Contains(c, "site=kungal") || !strings.Contains(c, "subject_author_id=940000003") {
			t.Errorf("history asks for this author on this site: %s", c)
		}
	}

	resp, body = f.reviewItem(t, "sess-mod", "9011")
	subject, _ := body["subject"].(map[string]any)
	author, _ = body["subject_author"].(map[string]any)
	profile, _ := author["profile"].(map[string]any)
	if resp.StatusCode != http.StatusOK || subject["state"] != "gone" || profile["id"] != fmt.Sprint(tsUserBanned) ||
		asInt(author["past_actioned_count"]) != 1 || asInt(author["past_dismissed_count"]) != 1 {
		t.Errorf("a gone subject keeps the author the trust service recorded, and a decided item is not its own past: %d %+v", resp.StatusCode, body)
	}

	resp, body = f.inbox(t, "sess-mod", url.Values{"author_id": {fmt.Sprint(tsUserBanned)}})
	if resp.StatusCode != http.StatusOK || fmt.Sprint(adminItemIDs(body)) != "[9001 9011 9010 9012]" || asInt(body["total"]) != 4 {
		t.Errorf("the inbox narrows to one author on this site: %d %v %+v", resp.StatusCode, adminItemIDs(body), body["total"])
	}
	resp, body = f.inbox(t, "sess-mod", url.Values{"author_id": {"0"}})
	wantProblem(t, resp, body, http.StatusBadRequest, "INVALID_PARAMETER")
}

func TestTrustThreadsReadAroundAPost(t *testing.T) {
	db := testdb.Open(t)
	const topicID, replyID, parentID, commentID, author = 958200001, 958200002, 958200003, 958200004, 958200009
	cleanup := func() {
		_ = db.Exec(`DELETE FROM topic_comment WHERE id BETWEEN 958200001 AND 958200999`).Error
		_ = db.Exec(`DELETE FROM topic_reply WHERE id BETWEEN 958200001 AND 958200999`).Error
		_ = db.Exec(`DELETE FROM topic WHERE id BETWEEN 958200001 AND 958200999`).Error
	}
	cleanup()
	t.Cleanup(cleanup)
	at := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO topic (
			id, title, content, view, status, category, status_update_time, created, updated,
			user_id, is_nsfw, access_scope, cover_images, like_count, dislike_count, reply_count, comment_count,
			favorite_count, upvote_count, view_7d, view_30d, hidden_by, last_reply_floor
		) VALUES (?, 'the topic', 'topic body', 0, 0, 'galgame', ?, ?, ?, ?, false, 'public', '', 0, 0, 0, 0, 0, 0, 0, 0, '', 0)`,
			[]any{topicID, at, at, at, author}},
		{`INSERT INTO topic_reply (id, content, floor, user_id, topic_id, status, like_count, created, updated)
			VALUES (?, 'reply body', 4, ?, ?, 1, 0, ?, ?)`, []any{replyID, author, topicID, at, at}},
		{`INSERT INTO topic_comment (id, content, topic_id, topic_reply_id, user_id, target_user_id, status, created, updated)
			VALUES (?, 'parent body', ?, ?, ?, ?, 0, ?, ?)`, []any{parentID, topicID, replyID, author, author, at, at}},
		{`INSERT INTO topic_comment (id, content, topic_id, topic_reply_id, user_id, target_user_id, parent_comment_id, status, created, updated)
			VALUES (?, 'comment body', ?, ?, ?, ?, ?, 0, ?, ?)`, []any{commentID, topicID, replyID, author, author, parentID, at, at}},
	} {
		if err := db.Exec(q.sql, q.args...).Error; err != nil {
			t.Fatalf("seed: %v", err)
		}
	}

	threads := (&App{DB: db}).trustThreads()
	ctx := context.Background()
	topic := trustapiv1.ThreadPost{Role: "topic", Title: "the topic", Markdown: "topic body", Path: "/topic/958200001", AuthorID: author, CreatedAt: at}
	reply := trustapiv1.ThreadPost{Role: "reply", Hidden: true, Floor: 4, Markdown: "reply body", Path: "/topic/958200001?reply=4", AuthorID: author, CreatedAt: at}
	parent := trustapiv1.ThreadPost{Role: "parent_comment", Markdown: "parent body", Path: "/topic/958200001?comment=958200003", AuthorID: author, CreatedAt: at}
	for _, c := range []struct {
		kind string
		id   int
		want []trustapiv1.ThreadPost
	}{
		{"forum_reply", replyID, []trustapiv1.ThreadPost{topic}},
		{"forum_comment", parentID, []trustapiv1.ThreadPost{topic, reply}},
		{"forum_comment", commentID, []trustapiv1.ThreadPost{topic, reply, parent}},
	} {
		got, err := threads[c.kind](ctx, c.id)
		if err != nil {
			t.Fatalf("%s %d: %v", c.kind, c.id, err)
		}
		for i := range got {
			if got[i].CreatedAt.Equal(at) {
				got[i].CreatedAt = at
			}
		}
		if fmt.Sprintf("%+v", got) != fmt.Sprintf("%+v", c.want) {
			t.Errorf("%s %d: a post is read against what it answers\n got %+v\nwant %+v", c.kind, c.id, got, c.want)
		}
	}
	if _, err := threads["forum_comment"](ctx, 958200999); !errors.Is(err, trustapiv1.ErrSubjectGone) {
		t.Errorf("a missing comment is gone, got %v", err)
	}
}

func TestTrustSubjectsReadModeratedCommunityPosts(t *testing.T) {
	db := testdb.Open(t)
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		var req struct {
			IDs []int64 `json:"ids"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		posts := map[int64]map[string]any{
			11: {"id": 11, "author_id": 55, "content_raw": "hidden text", "status": 1, "created_at": "2026-09-01T12:00:00Z"},
			12: {"id": 12, "author_id": 55, "content_raw": "deleted text", "status": 2},
			13: {"id": 13, "author_id": 55, "content_raw": "", "status": 2},
		}
		out := []any{}
		for _, id := range req.IDs {
			if p, ok := posts[id]; ok {
				out = append(out, map[string]any{"post": p, "thread": map[string]any{"thread_id": 1, "anchor_kind": communityclient.AnchorSiteGame, "anchor_id": "42"}})
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"posts": out}})
	}))
	defer srv.Close()

	resolve := (&App{DB: db, Community: communityclient.New(communityclient.Config{BaseURL: srv.URL, ClientID: "c", ClientSecret: "s"})}).
		trustSubjects()["community_post"]
	ctx := context.Background()
	hidden, err := resolve(ctx, 11)
	if err != nil || !hidden.Hidden || hidden.Deleted || hidden.Markdown != "hidden text" || hidden.AuthorID != 55 ||
		hidden.Path != "/galgame/42?comment=11" || !hidden.CreatedAt.Equal(time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)) {
		t.Errorf("a hidden post is read for the reviewer: %+v %v", hidden, err)
	}
	deleted, err := resolve(ctx, 12)
	if err != nil || !deleted.Deleted || deleted.Markdown != "deleted text" {
		t.Errorf("a deleted post keeps what it said: %+v %v", deleted, err)
	}
	for _, id := range []int{13, 14} {
		if _, err := resolve(ctx, id); !errors.Is(err, trustapiv1.ErrSubjectGone) {
			t.Errorf("post %d: a purged or missing post is gone, got %v", id, err)
		}
	}
	for _, p := range paths {
		if p != "/moderation/posts/resolve" {
			t.Errorf("the reviewer's read uses the moderation resolve, got %s", p)
		}
	}
}
