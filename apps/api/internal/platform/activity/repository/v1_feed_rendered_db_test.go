package repository

import (
	"testing"

	"kun-galgame-api/internal/infrastructure/database/testdb"
)

func TestUnrenderedRowIDsFollowsTheSubjectsWork(t *testing.T) {
	db := testdb.Open(t)
	const (
		work   = 2_000_460_001
		quiz   = 2_000_460_101
		user   = 2_000_460_901
		ownRow = 2_000_460_201
		other  = 2_000_460_203
	)
	clean := func() {
		testdb.Exec(t, db, `DELETE FROM feed_activity WHERE source_id BETWEEN $1 AND $2`, ownRow, other)
		testdb.Exec(t, db, `DELETE FROM galgame_quiz WHERE id = $1`, quiz)
		testdb.Exec(t, db, `DELETE FROM galgame WHERE id = $1`, work)
	}
	clean()
	t.Cleanup(clean)
	run := func(q string, args ...any) {
		t.Helper()
		testdb.Exec(t, db, q, args...)
	}
	run(`INSERT INTO galgame (id, updated, catalog_rendered) VALUES ($1, now(), false)`, work)
	run(`INSERT INTO galgame_quiz (id, user_id, category, type, difficulty, spoiler_level, question, description, content, explanation, hide_galgame, view, answer_count, correct_count, favorite_count, quality_sum, quality_count, comment_count, status_update_time, created, updated)
		VALUES ($1, $2, 'plot', 'single', 3, 'none', 'q', '', '{"options":["a","b"],"answer":1}'::jsonb, '', false, 0, 0, 0, 0, 0, 0, 0, now(), now(), now())`,
		quiz, user)
	run(`INSERT INTO galgame_quiz_galgame (quiz_id, work_id) VALUES ($1, $2)`, quiz, work)
	run(`INSERT INTO feed_activity (type, source_id, user_id, work_id, content, link, created) VALUES
		('GALGAME_RESOURCE_CREATION', $1, $2, $3, 'r', '/galgame/resource/1', now()),
		('TOPIC_CREATION', $4, $5, 0, 't', '/topic/1', now())`,
		ownRow, user, work, other, user)
	var ids []int64
	if testdb.Read(t, db, &ids, `SELECT id FROM feed_activity WHERE (type = 'GALGAME_QUIZ_CREATION' AND source_id = $1) OR source_id IN ($2, $3)
		ORDER BY source_id`, quiz, ownRow, other); len(ids) != 3 {
		t.Fatalf("ids %v", ids)
	}
	repo := NewActivityRepository(db)

	hidden, err := repo.UnrenderedRowIDs(t.Context(), ids)
	if err != nil {
		t.Fatal(err)
	}
	if len(hidden) != 2 || hidden[ids[2]] {
		t.Errorf("hidden = %v, want the work's own row and its quiz's row, not the topic", hidden)
	}

	run(`UPDATE galgame SET catalog_rendered = true WHERE id = $1`, work)
	if hidden, err = repo.UnrenderedRowIDs(t.Context(), ids); err != nil || len(hidden) != 0 {
		t.Errorf("after restore hidden = %v %v, want none", hidden, err)
	}
}
