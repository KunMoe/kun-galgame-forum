package repository

import (
	"testing"
	"time"

	"kun-galgame-api/internal/infrastructure/database/testdb"
)

func TestDeleteReadBefore(t *testing.T) {
	db := testdb.Open(t)
	const receiver = 971200001
	clean := func() { testdb.Exec(t, db, `DELETE FROM message WHERE receiver_id = $1`, receiver) }
	clean()
	t.Cleanup(clean)

	now := time.Now()
	day := 24 * time.Hour
	insert := func(typ, status string, age time.Duration) {
		t.Helper()
		at := now.Add(-age)
		testdb.Exec(t, db, `INSERT INTO message (content, link, status, type, sender_id, receiver_id, created, updated)
			VALUES ('c', '/topic/1', $1, $2, 971200002, $3, $4, $5)`, status, typ, receiver, at, at)
	}
	for range 5 {
		insert("liked", "read", 400*day)
	}
	insert("replied", "unread", 400*day)
	insert("solution", "read", 400*day)
	insert("liked", "read", 300*day)

	n, err := NewMessageRepository(db).DeleteReadBefore(t.Context(), now.Add(-365*day), 2)
	if err != nil {
		t.Fatal(err)
	}
	if n != 5 {
		t.Errorf("deleted %d rows, want the 5 read ones past the cutoff", n)
	}
	var left []string
	testdb.Read(t, db, &left, `SELECT type || ' ' || status FROM message WHERE receiver_id = $1 ORDER BY id`, receiver)
	want := []string{"replied unread", "solution read", "liked read"}
	if len(left) != len(want) {
		t.Fatalf("left %v, want %v", left, want)
	}
	for i := range want {
		if left[i] != want[i] {
			t.Errorf("left %v, want %v", left, want)
			break
		}
	}
}
