package app

import (
	"strconv"
	"testing"
	"time"

	"kun-galgame-api/internal/infrastructure/database/testdb"
	msgRepo "kun-galgame-api/internal/platform/message/repository"
)

func TestExpireReadNotificationsFollowsRetentionDays(t *testing.T) {
	db := testdb.Open(t)
	const receiver = 971300001
	clean := func() { testdb.Exec(t, db, `DELETE FROM message WHERE receiver_id = $1`, receiver) }
	clean()
	t.Cleanup(clean)
	repo := msgRepo.NewMessageRepository(db)

	days := func(n int) func() int { return func() int { return n } }
	now := time.Now()
	for _, age := range []int{40, 20} {
		at := now.AddDate(0, 0, -age)
		testdb.Exec(t, db, `INSERT INTO message (content, link, status, type, sender_id, receiver_id, created, updated)
			VALUES ($1, '/topic/1', 'read', 'liked', 971300002, $2, $3, $4)`, strconv.Itoa(age), receiver, at, at)
	}
	count := func() int64 {
		var n int64
		testdb.Read(t, db, &n, `SELECT COUNT(*) FROM message WHERE receiver_id = $1`, receiver)
		return n
	}
	expireReadNotifications(repo, days(0))(t.Context())
	if got := count(); got != 2 {
		t.Fatalf("a retention of 0 deleted rows: %d left, want 2", got)
	}
	expireReadNotifications(repo, days(30))(t.Context())
	var left []string
	testdb.Read(t, db, &left, `SELECT content FROM message WHERE receiver_id = $1 ORDER BY id`, receiver)
	if len(left) != 1 || left[0] != "20" {
		t.Errorf("left %v, want only the 20-day-old row", left)
	}
}
