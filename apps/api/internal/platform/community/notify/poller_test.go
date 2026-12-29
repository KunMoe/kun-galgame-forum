package notify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"kun-galgame-api/internal/infrastructure/database/testdb"
	"kun-galgame-api/internal/platform/community/anchor"
	msgRepo "kun-galgame-api/internal/platform/message/repository"
	"kun-galgame-api/pkg/communityclient"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestWritePageKind8Followed(t *testing.T) {
	db := testdb.Open(t)
	ensureMirrorSchema(t, db)
	repo := msgRepo.NewMessageRepository(db)
	const nid int64 = 9_100_000_801
	testdb.Exec(t, db, "DELETE FROM message WHERE community_notification_id = $1", nid)
	t.Cleanup(func() { testdb.Exec(t, db, "DELETE FROM message WHERE community_notification_id = $1", nid) })

	resolves := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/posts/resolve" {
			resolves++
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"posts": []any{}}})
	}))
	t.Cleanup(srv.Close)
	cli := communityclient.New(communityclient.Config{BaseURL: srv.URL, ClientID: "c", ClientSecret: "s"})
	p := New(cli, repo, anchor.New(nil, nil), nil)

	actor := int64(9)
	note := communityclient.NotificationView{
		ID: nid, UserID: 3, Kind: communityclient.InboxFollowed,
		ActorID: &actor, ActorCount: 2, ItemCount: 2,
		UpdatedAt: "2026-09-25T00:00:00Z", Seq: 10,
	}
	if err := p.writePage(context.Background(), []communityclient.NotificationView{note}); err != nil {
		t.Fatalf("writePage: %v", err)
	}
	if resolves != 0 {
		t.Fatalf("kind 8 resolved posts: %d", resolves)
	}
	var typ, link, status string
	var sender, actorCount, itemCount int
	var thread *int64
	if err := db.QueryRow(t.Context(), `SELECT type, link, status, sender_id, actor_count, item_count, community_thread_id
		FROM message WHERE community_notification_id = $1`, nid).
		Scan(&typ, &link, &status, &sender, &actorCount, &itemCount, &thread); err != nil {
		t.Fatalf("row: %v", err)
	}
	if typ != "user-followed" || link != "/user/9" || status != "unread" || sender != 9 || actorCount != 2 || itemCount != 2 || thread != nil {
		t.Fatalf("row type=%s link=%s status=%s sender=%d actor=%d item=%d thread=%v",
			typ, link, status, sender, actorCount, itemCount, thread)
	}

	note.Seq = 20
	note.ActorCount = 5
	note.ItemCount = 5
	note.UpdatedAt = "2026-09-25T01:00:00Z"
	if err := p.writePage(context.Background(), []communityclient.NotificationView{note}); err != nil {
		t.Fatalf("fold: %v", err)
	}
	if err := db.QueryRow(t.Context(), `SELECT actor_count, item_count FROM message WHERE community_notification_id = $1`, nid).
		Scan(&actorCount, &itemCount); err != nil {
		t.Fatalf("reload: %v", err)
	}
	if actorCount != 5 || itemCount != 5 {
		t.Fatalf("folded actor=%d item=%d, want 5 5", actorCount, itemCount)
	}
}

func TestWritePageKind9WritesNothing(t *testing.T) {
	db := testdb.Open(t)
	ensureMirrorSchema(t, db)
	repo := msgRepo.NewMessageRepository(db)
	const nid int64 = 9_100_000_901
	testdb.Exec(t, db, "DELETE FROM message WHERE community_notification_id = $1", nid)
	t.Cleanup(func() { testdb.Exec(t, db, "DELETE FROM message WHERE community_notification_id = $1", nid) })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"posts": []any{}}})
	}))
	t.Cleanup(srv.Close)
	cli := communityclient.New(communityclient.Config{BaseURL: srv.URL, ClientID: "c", ClientSecret: "s"})
	p := New(cli, repo, anchor.New(nil, nil), nil)

	actor := int64(9)
	note := communityclient.NotificationView{
		ID: nid, UserID: 3, Kind: communityclient.InboxFolloweeTopic,
		ActorID: &actor, ActorCount: 1, ItemCount: 1,
		UpdatedAt: time.Now().UTC().Format(time.RFC3339), Seq: 1,
	}
	if err := p.writePage(context.Background(), []communityclient.NotificationView{note}); err != nil {
		t.Fatalf("writePage: %v", err)
	}
	var n int64
	testdb.Read(t, db, &n, `SELECT COUNT(*) FROM message WHERE community_notification_id = $1`, nid)
	if n != 0 {
		t.Fatalf("kind 9 wrote %d rows", n)
	}
}

func TestWritePageKind10FolloweeActivity(t *testing.T) {
	db := testdb.Open(t)
	ensureMirrorSchema(t, db)
	repo := msgRepo.NewMessageRepository(db)
	const nid int64 = 9_100_000_101
	testdb.Exec(t, db, "DELETE FROM message WHERE community_notification_id = $1", nid)
	t.Cleanup(func() { testdb.Exec(t, db, "DELETE FROM message WHERE community_notification_id = $1", nid) })

	resolves := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/posts/resolve" {
			resolves++
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"posts": []any{}}})
	}))
	t.Cleanup(srv.Close)
	cli := communityclient.New(communityclient.Config{BaseURL: srv.URL, ClientID: "c", ClientSecret: "s"})
	p := New(cli, repo, anchor.New(nil, nil), nil)

	actor := int64(9)
	note := communityclient.NotificationView{
		ID: nid, UserID: 3, Kind: communityclient.InboxFolloweeActivity,
		ActorID: &actor, ActorCount: 1, ItemCount: 2,
		UpdatedAt: "2026-09-26T00:00:00Z", Seq: 10,
		Activity: &communityclient.NotificationActivityView{
			Title: "Hello topic", URL: "https://www.kungal.com/topic/12",
		},
	}
	if err := p.writePage(context.Background(), []communityclient.NotificationView{note}); err != nil {
		t.Fatalf("writePage: %v", err)
	}
	if resolves != 0 {
		t.Fatalf("kind 10 resolved posts: %d", resolves)
	}
	var typ, link, status, content string
	var sender, actorCount, itemCount int
	var thread *int64
	if err := db.QueryRow(t.Context(), `SELECT type, link, status, content, sender_id, actor_count, item_count, community_thread_id
		FROM message WHERE community_notification_id = $1`, nid).
		Scan(&typ, &link, &status, &content, &sender, &actorCount, &itemCount, &thread); err != nil {
		t.Fatalf("row: %v", err)
	}
	if typ != "followee-activity" || link != "/topic/12" || status != "unread" || content != "Hello topic" ||
		sender != 9 || actorCount != 1 || itemCount != 2 || thread != nil {
		t.Fatalf("row type=%s link=%s status=%s content=%s sender=%d actor=%d item=%d thread=%v",
			typ, link, status, content, sender, actorCount, itemCount, thread)
	}

	note.ItemCount = 0
	note.Seq = 20
	note.Activity = nil
	if err := p.writePage(context.Background(), []communityclient.NotificationView{note}); err != nil {
		t.Fatalf("retract: %v", err)
	}
	var n int64
	testdb.Read(t, db, &n, `SELECT COUNT(*) FROM message WHERE community_notification_id = $1`, nid)
	if n != 0 {
		t.Fatalf("item_count 0 left %d rows", n)
	}

	note.ItemCount = 1
	note.Seq = 30
	note.Activity = &communityclient.NotificationActivityView{
		Title: "Again", URL: "https://www.kungal.com/topic/12",
	}
	if err := p.writePage(context.Background(), []communityclient.NotificationView{note}); err != nil {
		t.Fatalf("reinsert: %v", err)
	}
	testdb.Read(t, db, &n, `SELECT COUNT(*) FROM message WHERE community_notification_id = $1`, nid)
	if n != 1 {
		t.Fatalf("higher seq did not re-insert, count=%d", n)
	}
}

func TestWritePageKind11NoticeFoldsByID(t *testing.T) {
	db := testdb.Open(t)
	ensureMirrorSchema(t, db)
	repo := msgRepo.NewMessageRepository(db)
	const nid int64 = 9_100_001_101
	testdb.Exec(t, db, "DELETE FROM message WHERE community_notification_id = $1", nid)
	t.Cleanup(func() { testdb.Exec(t, db, "DELETE FROM message WHERE community_notification_id = $1", nid) })

	resolves := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/posts/resolve" {
			resolves++
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"posts": []any{}}})
	}))
	t.Cleanup(srv.Close)
	cli := communityclient.New(communityclient.Config{BaseURL: srv.URL, ClientID: "c", ClientSecret: "s"})
	p := New(cli, repo, anchor.New(nil, nil), nil)

	note := communityclient.NotificationView{
		ID: nid, UserID: 3, Kind: communityclient.InboxNotice, ItemCount: 1,
		UpdatedAt: "2026-10-11T00:00:00Z", Seq: 10,
		Notice: &communityclient.NotificationNoticeView{
			ID: 1, Topic: "shop_restock", Ref: "offer:7",
			Title: "你订阅的「DLsite 1000 円优惠券」补货了", URL: "https://www.kungal.com/shop",
		},
	}
	if err := p.writePage(context.Background(), []communityclient.NotificationView{note}); err != nil {
		t.Fatalf("writePage: %v", err)
	}
	if resolves != 0 {
		t.Fatalf("kind 11 resolved posts: %d", resolves)
	}
	var typ, link, status, content string
	var sender, itemCount int
	var thread *int64
	if err := db.QueryRow(t.Context(), `SELECT type, link, status, content, sender_id, item_count, community_thread_id
		FROM message WHERE community_notification_id = $1`, nid).
		Scan(&typ, &link, &status, &content, &sender, &itemCount, &thread); err != nil {
		t.Fatalf("row: %v", err)
	}
	if typ != "notice" || link != "/shop" || status != "unread" || content != note.Notice.Title ||
		sender != 0 || itemCount != 1 || thread != nil {
		t.Fatalf("row type=%s link=%s status=%s content=%s sender=%d item=%d thread=%v",
			typ, link, status, content, sender, itemCount, thread)
	}

	note.Seq = 20
	note.ItemCount = 2
	note.UpdatedAt = "2026-10-12T00:00:00Z"
	note.Notice = &communityclient.NotificationNoticeView{
		ID: 2, Topic: "shop_restock", Ref: "offer:7",
		Title: "你订阅的「DLsite 2000 円优惠券」补货了", URL: "https://www.kungal.com/shop",
	}
	if err := p.writePage(context.Background(), []communityclient.NotificationView{note}); err != nil {
		t.Fatalf("fold: %v", err)
	}
	var n int64
	testdb.Read(t, db, &n, `SELECT COUNT(*) FROM message WHERE community_notification_id = $1`, nid)
	if err := db.QueryRow(t.Context(), `SELECT content, item_count FROM message WHERE community_notification_id = $1`, nid).
		Scan(&content, &itemCount); err != nil {
		t.Fatalf("reload: %v", err)
	}
	if n != 1 || itemCount != 2 || content != note.Notice.Title {
		t.Fatalf("folded rows=%d item=%d content=%s", n, itemCount, content)
	}
}

func TestWritePageKind10OlderRetractDoesNotDelete(t *testing.T) {
	db := testdb.Open(t)
	ensureMirrorSchema(t, db)
	repo := msgRepo.NewMessageRepository(db)
	const nid int64 = 9_100_000_102
	testdb.Exec(t, db, "DELETE FROM message WHERE community_notification_id = $1", nid)
	t.Cleanup(func() { testdb.Exec(t, db, "DELETE FROM message WHERE community_notification_id = $1", nid) })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"posts": []any{}}})
	}))
	t.Cleanup(srv.Close)
	cli := communityclient.New(communityclient.Config{BaseURL: srv.URL, ClientID: "c", ClientSecret: "s"})
	p := New(cli, repo, anchor.New(nil, nil), nil)

	actor := int64(9)
	note := communityclient.NotificationView{
		ID: nid, UserID: 3, Kind: communityclient.InboxFolloweeActivity,
		ActorID: &actor, ActorCount: 1, ItemCount: 2,
		UpdatedAt: time.Now().UTC().Format(time.RFC3339), Seq: 20,
		Activity: &communityclient.NotificationActivityView{
			Title: "Live", URL: "https://www.kungal.com/topic/1",
		},
	}
	if err := p.writePage(context.Background(), []communityclient.NotificationView{note}); err != nil {
		t.Fatalf("insert: %v", err)
	}
	older := note
	older.Seq = 10
	older.ItemCount = 0
	older.Activity = nil
	if err := p.writePage(context.Background(), []communityclient.NotificationView{older}); err != nil {
		t.Fatalf("older retract: %v", err)
	}
	var n int64
	testdb.Read(t, db, &n, `SELECT COUNT(*) FROM message WHERE community_notification_id = $1`, nid)
	if n != 1 {
		t.Fatalf("older seq deleted the newer row, count=%d", n)
	}
}

func TestWritePageKind10RetractDeletesReadRow(t *testing.T) {
	db := testdb.Open(t)
	ensureMirrorSchema(t, db)
	repo := msgRepo.NewMessageRepository(db)
	const nid int64 = 9_100_000_103
	testdb.Exec(t, db, "DELETE FROM message WHERE community_notification_id = $1", nid)
	t.Cleanup(func() { testdb.Exec(t, db, "DELETE FROM message WHERE community_notification_id = $1", nid) })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"posts": []any{}}})
	}))
	t.Cleanup(srv.Close)
	cli := communityclient.New(communityclient.Config{BaseURL: srv.URL, ClientID: "c", ClientSecret: "s"})
	p := New(cli, repo, anchor.New(nil, nil), nil)

	actor := int64(9)
	note := communityclient.NotificationView{
		ID: nid, UserID: 3, Kind: communityclient.InboxFolloweeActivity,
		ActorID: &actor, ActorCount: 1, ItemCount: 1,
		UpdatedAt: time.Now().UTC().Format(time.RFC3339), Seq: 10,
		Activity: &communityclient.NotificationActivityView{
			Title: "Read already", URL: "https://www.kungal.com/topic/1",
		},
	}
	if err := p.writePage(context.Background(), []communityclient.NotificationView{note}); err != nil {
		t.Fatalf("insert: %v", err)
	}
	testdb.Exec(t, db, `UPDATE message SET status = 'read' WHERE community_notification_id = $1`, nid)
	readAt := time.Now().UTC().Format(time.RFC3339)
	note.Seq, note.ItemCount, note.Activity, note.ReadAt = 20, 0, nil, &readAt
	if err := p.writePage(context.Background(), []communityclient.NotificationView{note}); err != nil {
		t.Fatalf("retract: %v", err)
	}
	var n int64
	testdb.Read(t, db, &n, `SELECT COUNT(*) FROM message WHERE community_notification_id = $1`, nid)
	if n != 0 {
		t.Fatalf("a retraction of a read notification left %d rows", n)
	}
}

func ensureMirrorSchema(t *testing.T, db *pgxpool.Pool) {
	t.Helper()
	for _, stmt := range []string{
		`ALTER TABLE message ADD COLUMN IF NOT EXISTS community_notification_id bigint NULL`,
		`ALTER TABLE message ADD COLUMN IF NOT EXISTS community_seq bigint NULL`,
		`ALTER TABLE message ADD COLUMN IF NOT EXISTS community_thread_id bigint NULL`,
		`ALTER TABLE message ADD COLUMN IF NOT EXISTS community_post_number integer NULL`,
		`ALTER TABLE message ADD COLUMN IF NOT EXISTS item_count integer NOT NULL DEFAULT 1`,
		`ALTER TABLE message ADD COLUMN IF NOT EXISTS actor_count integer NOT NULL DEFAULT 1`,
		`CREATE UNIQUE INDEX IF NOT EXISTS message_community_notification_id_key ON message (community_notification_id) WHERE community_notification_id IS NOT NULL`,
	} {
		testdb.Exec(t, db, stmt)
	}
}
