package repository

import (
	"testing"

	"kun-galgame-api/internal/infrastructure/database/testdb"
)

func TestFavoriteRowsFollowTheirTopic(t *testing.T) {
	db := testdb.Open(t)
	const (
		topic = 2_000_480_001
		fan   = 2_000_480_901
		other = 2_000_480_902
	)
	clean := func() {
		testdb.Exec(t, db, `DELETE FROM topic_favorite WHERE topic_id = $1`, topic)
		testdb.Exec(t, db, `DELETE FROM topic WHERE id = $1`, topic)
		testdb.Exec(t, db, `DELETE FROM feed_activity WHERE user_id IN ($1, $2)`, fan, other)
	}
	clean()
	t.Cleanup(clean)
	run := func(q string, args ...any) {
		t.Helper()
		testdb.Exec(t, db, q, args...)
	}
	rows := func() (n int, scope, link string) {
		t.Helper()
		if err := db.QueryRow(t.Context(), `SELECT count(*), COALESCE(max(access_scope), ''), COALESCE(max(link), '') FROM feed_activity WHERE type = 'TOPIC_FAVORITE' AND user_id = $1`, fan).Scan(&n, &scope, &link); err != nil {
			t.Fatal(err)
		}
		return n, scope, link
	}

	run(`INSERT INTO topic (id, title, content, category, user_id, updated) VALUES ($1, 't', 'c', 'galgame', $2, now())`, topic, other)
	run(`INSERT INTO topic_favorite (topic_id, user_id, updated) VALUES ($1, $2, now())`, topic, fan)
	if n, scope, link := rows(); n != 1 || scope != "public" || link != "/topic/2000480001" {
		t.Fatalf("favorite rows %d scope %q link %q, want 1 public /topic/2000480001", n, scope, link)
	}

	run(`UPDATE topic SET access_scope = 'login' WHERE id = $1`, topic)
	if n, scope, _ := rows(); n != 1 || scope != "login" {
		t.Errorf("after login: favorite rows %d scope %q, want 1 login", n, scope)
	}
	run(`UPDATE topic SET access_scope = 'role' WHERE id = $1`, topic)
	if n, _, _ := rows(); n != 0 {
		t.Errorf("a role topic kept %d favorite rows", n)
	}
	run(`UPDATE topic SET access_scope = 'public' WHERE id = $1`, topic)
	if n, _, _ := rows(); n != 1 {
		t.Errorf("back to public: %d favorite rows, want 1", n)
	}

	run(`DELETE FROM topic_favorite WHERE topic_id = $1 AND user_id = $2`, topic, fan)
	if n, _, _ := rows(); n != 0 {
		t.Errorf("an unfavorited topic kept its row")
	}
	var queued int
	testdb.Read(t, db, &queued, `SELECT count(*) FROM activity_push_queue WHERE type = 'TOPIC_FAVORITE'`)
	if queued == 0 {
		t.Error("favorite rows never reached the push queue")
	}
}
