package repository

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"kun-galgame-api/internal/infrastructure/database/testdb"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	ufUserBoth    = 2_000_350_911
	ufUserDead    = 2_000_350_912
	ufUserPurged  = 2_000_350_913
	ufFolded      = 2_000_350_003
	ufDay         = "2026-10-01"
	ufSurvivorRes = 2_000_350_301
)

func unfoldFixture(t *testing.T) (*pgxpool.Pool, func(string, ...any)) {
	t.Helper()
	db, run := mergeFixture(t)
	cleanup := func() {
		ids := []int{mfDead, mfSurvivor, ufFolded}
		testdb.Exec(t, db, "DELETE FROM galgame_merge_fold WHERE old_work_id = ANY($1) OR new_work_id = ANY($2)", ids, ids)
		testdb.Exec(t, db, "DELETE FROM galgame_merge_discarded WHERE old_work_id = ANY($1)", ids)
		testdb.Exec(t, db, "DELETE FROM galgame_like WHERE work_id = ANY($1)", ids)
		testdb.Exec(t, db, "DELETE FROM galgame_contributor WHERE work_id = ANY($1)", ids)
		testdb.Exec(t, db, "DELETE FROM galgame_quiz_galgame WHERE work_id = ANY($1)", ids)
		testdb.Exec(t, db, "DELETE FROM galgame_view_daily WHERE entity_id = ANY($1)", ids)
		testdb.Exec(t, db, "DELETE FROM galgame_resource WHERE work_id = ANY($1)", ids)
		testdb.Exec(t, db, "DELETE FROM galgame WHERE id = ANY($1)", ids)
		testdb.Exec(t, db, "DELETE FROM user_purge_archive WHERE target_user_id = $1", ufUserPurged)
	}
	cleanup()
	t.Cleanup(cleanup)
	return db, run
}

func seedUnfold(t *testing.T, db *pgxpool.Pool, run func(string, ...any)) {
	t.Helper()
	seed(t, db, mfDead, new("sfw"))
	run(`UPDATE galgame SET view = 7, created = '2021-01-01' WHERE id = $1`, mfDead)
	run(`INSERT INTO galgame (id, view, published, created, updated) VALUES ($1, 2, false, '2024-01-01', now())`, mfSurvivor)
	run(`INSERT INTO galgame_like (work_id, user_id, updated) VALUES ($1, $2, now()), ($3, $4, now()), ($5, $6, now())`,
		mfDead, ufUserBoth, mfSurvivor, ufUserBoth, mfDead, ufUserDead)
	run(`INSERT INTO galgame_contributor (work_id, user_id, first_at, last_at, revision_count, source)
		VALUES ($1, $2, '2025-01-01', '2025-02-01', 3, 1), ($3, $4, '2025-03-01', '2025-04-01', 5, 1)`,
		mfDead, ufUserBoth, mfSurvivor, ufUserBoth)
	run(`INSERT INTO galgame_quiz (id, user_id, category, type, difficulty, spoiler_level, question, description, content, explanation, hide_galgame, view, answer_count, correct_count, favorite_count, quality_sum, quality_count, comment_count, status_update_time, created, updated)
		VALUES ($1, $2, 'plot', 'single', 3, 'none', 'q', '', '{"options":["a","b"],"answer":1}'::jsonb, '', false, 0, 0, 0, 0, 0, 0, 0, now(), now(), now())`,
		mfQuiz, mfAuthor)
	run(`INSERT INTO galgame_quiz_galgame (quiz_id, work_id) VALUES ($1, $2)`, mfQuiz, mfDead)
	run(`INSERT INTO galgame_view_daily (entity_id, day, count) VALUES ($1, $2, 3), ($3, $4, 2)`, mfDead, ufDay, mfSurvivor, ufDay)
	run(`INSERT INTO feed_activity (type, source_id, user_id, work_id, content, link, created)
		VALUES ('GALGAME_COMMENT_CREATION', $1, $2, $3, 'c', '/galgame/2000350001', now())`, mfComment, mfAuthor, mfDead)
}

func TestUnfoldPutsEverythingBackAndKeepsWhatCameAfter(t *testing.T) {
	db, run := unfoldFixture(t)
	seedUnfold(t, db, run)
	repo := NewFolds(db)

	counts, err := repo.Fold(t.Context(), mfDead, mfSurvivor)
	if err != nil {
		t.Fatalf("fold: %v", err)
	}
	if counts.FoldID == 0 {
		t.Fatal("fold wrote no ledger")
	}
	run(`INSERT INTO galgame_resource (id, work_id, user_id, platform, language, type, updated) VALUES ($1, $2, 1, 'windows', 'ja', 'game', now())`,
		ufSurvivorRes, mfSurvivor)

	report, err := repo.Unfold(t.Context(), mfDead)
	if err != nil {
		t.Fatalf("unfold: %v", err)
	}
	if report == nil || len(report.Problems) != 0 {
		t.Fatalf("report = %+v, want a clean undo", report)
	}

	var dead struct {
		View      int
		Published bool
	}
	testdb.Read(t, db, &dead, `SELECT view, published FROM galgame WHERE id = $1`, mfDead)
	if dead.View != 7 || !dead.Published {
		t.Errorf("old work row = %+v, want it back as it was", dead)
	}
	if n := scalar(t, db, `SELECT count(*) FROM galgame_resource WHERE work_id = $1 AND id <> $2`, mfDead, ufSurvivorRes); n != 1 {
		t.Errorf("old work resources = %d, want its own one back", n)
	}
	if n := scalar(t, db, `SELECT work_id FROM galgame_resource WHERE id = $1`, ufSurvivorRes); n != mfSurvivor {
		t.Errorf("a resource posted on the survivor after the merge moved to %d", n)
	}
	if n := scalar(t, db, `SELECT count(*) FROM galgame_like WHERE work_id = $1`, mfDead); n != 2 {
		t.Errorf("old work likes = %d, want both (one moved, one dropped)", n)
	}
	if n := scalar(t, db, `SELECT count(*) FROM galgame_like WHERE work_id = $1 AND user_id = $2`, mfSurvivor, ufUserBoth); n != 1 {
		t.Errorf("survivor lost its own like")
	}
	if n := scalar(t, db, `SELECT revision_count FROM galgame_contributor WHERE work_id = $1 AND user_id = $2`, mfDead, ufUserBoth); n != 3 {
		t.Errorf("old work contributor revisions = %d, want 3", n)
	}
	var survivorContrib struct {
		RevisionCount int
		FirstAt       string
	}
	testdb.Read(t, db, &survivorContrib, `SELECT revision_count, first_at::date::text AS first_at FROM galgame_contributor WHERE work_id = $1 AND user_id = $2`,
		mfSurvivor, ufUserBoth)
	if survivorContrib.RevisionCount != 5 || survivorContrib.FirstAt != "2025-03-01" {
		t.Errorf("survivor contributor = %+v, want 5 revisions from 2025-03-01 again", survivorContrib)
	}
	if n := scalar(t, db, `SELECT count(*) FROM galgame_quiz_galgame WHERE quiz_id = $1 AND work_id = $2`, mfQuiz, mfDead); n != 1 {
		t.Errorf("quiz link not back on the old work")
	}
	if n := scalar(t, db, `SELECT count FROM galgame_view_daily WHERE entity_id = $1 AND day = $2`, mfDead, ufDay); n != 3 {
		t.Errorf("old work views = %d, want 3", n)
	}
	if n := scalar(t, db, `SELECT count FROM galgame_view_daily WHERE entity_id = $1 AND day = $2`, mfSurvivor, ufDay); n != 2 {
		t.Errorf("survivor views = %d, want 2", n)
	}
	var feed struct {
		WorkID int
		Link   string
	}
	testdb.Read(t, db, &feed, `SELECT work_id, link FROM feed_activity WHERE type = 'GALGAME_COMMENT_CREATION' AND source_id = $1`, mfComment)
	if feed.WorkID != mfDead || feed.Link != "/galgame/2000350001" {
		t.Errorf("feed row = %+v, want it back on the old work", feed)
	}
	var survivor struct {
		View          int
		Published     bool
		ResourceCount int
	}
	testdb.Read(t, db, &survivor, `SELECT view, published, resource_count FROM galgame WHERE id = $1`, mfSurvivor)
	if survivor.View != 2 || !survivor.Published || survivor.ResourceCount != 1 {
		t.Errorf("survivor = %+v, want its own views, its own resource, and published because of it", survivor)
	}
	if n := scalar(t, db, `SELECT count(*) FROM galgame_merge_fold WHERE id = $1 AND undone_at IS NOT NULL`, counts.FoldID); n != 1 {
		t.Errorf("fold not marked undone")
	}
	if again, err := repo.Unfold(t.Context(), mfDead); err != nil || again != nil {
		t.Errorf("a second undo = %+v %v, want nothing to do", again, err)
	}
}

func TestUnfoldFollowsAChainAndDeletesASurvivorItCreated(t *testing.T) {
	db, run := unfoldFixture(t)
	seed(t, db, mfDead, new("sfw"))
	repo := NewFolds(db)

	if _, err := repo.Fold(t.Context(), mfDead, mfSurvivor); err != nil {
		t.Fatalf("fold: %v", err)
	}
	if _, err := repo.Fold(t.Context(), mfSurvivor, ufFolded); err != nil {
		t.Fatalf("second fold: %v", err)
	}
	if n := scalar(t, db, `SELECT count(*) FROM galgame_resource WHERE work_id = $1`, ufFolded); n != 1 {
		t.Fatalf("chain did not carry the resource to %d", ufFolded)
	}

	report, err := repo.Unfold(t.Context(), mfDead)
	if err != nil {
		t.Fatalf("unfold: %v", err)
	}
	if n := scalar(t, db, `SELECT count(*) FROM galgame_resource WHERE work_id = $1`, mfDead); n != 1 {
		t.Errorf("the resource did not come back from the end of the chain")
	}
	if len(report.Problems) != 1 || report.Problems[0].Reason != UnfoldSurvivorFolded {
		t.Errorf("problems = %+v, want the survivor row reported as folded further", report.Problems)
	}
	_ = run
}

func TestUnfoldDeletesASurvivorRowItCreatedAndRecordsAPurgedUser(t *testing.T) {
	db, run := unfoldFixture(t)
	seed(t, db, mfDead, new("sfw"))
	run(`INSERT INTO galgame (id, updated) VALUES ($1, now())`, mfSurvivor)
	run(`INSERT INTO galgame_like (work_id, user_id, updated) VALUES ($1, $2, now()), ($3, $4, now())`,
		mfDead, ufUserPurged, mfSurvivor, ufUserPurged)
	repo := NewFolds(db)
	if _, err := repo.Fold(t.Context(), mfDead, mfSurvivor); err != nil {
		t.Fatalf("fold: %v", err)
	}
	run(`INSERT INTO user_purge_archive (purge_id, operator_id, target_user_id, table_name, operation, row_pk, row_data)
		VALUES (gen_random_uuid(), 1, $1, 'galgame_like', 'delete', '{}', '{}')`, ufUserPurged)

	report, err := repo.Unfold(t.Context(), mfDead)
	if err != nil {
		t.Fatalf("unfold: %v", err)
	}
	if len(report.Problems) != 1 || report.Problems[0].Reason != UnfoldPurgedUser {
		t.Errorf("problems = %+v, want the purged user's like held back", report.Problems)
	}
	var stored []UnfoldProblem
	var raw string
	testdb.Read(t, db, &raw, `SELECT undo_problems::text FROM galgame_merge_fold WHERE old_work_id = $1`, mfDead)
	if err := json.Unmarshal([]byte(raw), &stored); err != nil || len(stored) != 1 {
		t.Errorf("undo_problems = %s, want the problem recorded for the admin page", raw)
	}

	db2, run2 := unfoldFixture(t)
	seed(t, db2, mfDead, new("sfw"))
	repo2 := NewFolds(db2)
	if _, err := repo2.Fold(t.Context(), mfDead, mfSurvivor); err != nil {
		t.Fatalf("fold: %v", err)
	}
	if _, err := repo2.Unfold(t.Context(), mfDead); err != nil {
		t.Fatalf("unfold: %v", err)
	}
	if n := scalar(t, db2, `SELECT count(*) FROM galgame WHERE id = $1`, mfSurvivor); n != 0 {
		t.Errorf("the survivor row the fold created outlived the undo")
	}
	_ = run2
}

func unfoldAll(t *testing.T, repo *Folds, oldID int) []*UnfoldReport {
	t.Helper()
	var reports []*UnfoldReport
	for range 8 {
		r, err := repo.Unfold(t.Context(), oldID)
		if err != nil {
			t.Fatalf("unfold: %v", err)
		}
		if r == nil {
			return reports
		}
		reports = append(reports, r)
	}
	t.Fatal("unfold never ran out of folds")
	return nil
}

func TestUnfoldWhenTheOldWorkHadNoLocalRow(t *testing.T) {
	db, run := unfoldFixture(t)
	run(`INSERT INTO galgame (id, view, updated) VALUES ($1, 4, now())`, mfSurvivor)
	run(`INSERT INTO galgame_quiz (id, user_id, category, type, difficulty, spoiler_level, question, description, content, explanation, hide_galgame, view, answer_count, correct_count, favorite_count, quality_sum, quality_count, comment_count, status_update_time, created, updated)
		VALUES ($1, $2, 'plot', 'single', 3, 'none', 'q', '', '{"options":["a","b"],"answer":1}'::jsonb, '', false, 0, 0, 0, 0, 0, 0, 0, now(), now(), now())`,
		mfQuiz, mfAuthor)
	run(`INSERT INTO galgame_quiz_galgame (quiz_id, work_id) VALUES ($1, $2)`, mfQuiz, mfDead)
	repo := NewFolds(db)
	if _, err := repo.Fold(t.Context(), mfDead, mfSurvivor); err != nil {
		t.Fatalf("fold: %v", err)
	}

	reports := unfoldAll(t, repo, mfDead)
	if len(reports) != 1 || len(reports[0].Problems) != 0 {
		t.Fatalf("reports = %+v", reports)
	}
	if n := scalar(t, db, `SELECT count(*) FROM galgame_quiz_galgame WHERE quiz_id = $1 AND work_id = $2`, mfQuiz, mfDead); n != 1 {
		t.Errorf("quiz link not back")
	}
	if n := scalar(t, db, `SELECT view FROM galgame WHERE id = $1`, mfSurvivor); n != 4 {
		t.Errorf("survivor view = %d, want its own 4", n)
	}
}

func TestUnfoldRecordsARowTheDatabaseRefusesAndCarriesOn(t *testing.T) {
	db, run := unfoldFixture(t)
	seed(t, db, mfDead, new("sfw"))
	run(`INSERT INTO galgame (id, updated) VALUES ($1, now())`, mfSurvivor)
	run(`INSERT INTO galgame_quiz (id, user_id, category, type, difficulty, spoiler_level, question, description, content, explanation, hide_galgame, view, answer_count, correct_count, favorite_count, quality_sum, quality_count, comment_count, status_update_time, created, updated)
		VALUES ($1, $2, 'plot', 'single', 3, 'none', 'q', '', '{"options":["a","b"],"answer":1}'::jsonb, '', false, 0, 0, 0, 0, 0, 0, 0, now(), now(), now())`,
		mfQuiz, mfAuthor)
	run(`INSERT INTO galgame_quiz_galgame (quiz_id, work_id) VALUES ($1, $2), ($3, $4)`, mfQuiz, mfDead, mfQuiz, mfSurvivor)
	repo := NewFolds(db)
	if _, err := repo.Fold(t.Context(), mfDead, mfSurvivor); err != nil {
		t.Fatalf("fold: %v", err)
	}
	run(`DELETE FROM galgame_quiz WHERE id = $1`, mfQuiz)

	reports := unfoldAll(t, repo, mfDead)
	if len(reports) != 1 || len(reports[0].Problems) != 1 || reports[0].Problems[0].Reason != UnfoldGone {
		t.Fatalf("reports = %+v, want the deleted quiz's link recorded as gone", reports)
	}
	if n := scalar(t, db, `SELECT count(*) FROM galgame_resource WHERE work_id = $1`, mfDead); n != 1 {
		t.Errorf("the rest of the undo did not happen")
	}
}

func TestUnfoldClearsTheOldWorksFlagsOffASurvivorItCreated(t *testing.T) {
	db, run := unfoldFixture(t)
	seed(t, db, mfDead, new("sfw"))
	run(`UPDATE galgame SET resource_publish_banned = true, creator_user_id = $1 WHERE id = $2`, mfAuthor, mfDead)
	repo := NewFolds(db)
	if _, err := repo.Fold(t.Context(), mfDead, mfSurvivor); err != nil {
		t.Fatalf("fold: %v", err)
	}
	run(`INSERT INTO galgame_like (work_id, user_id, updated) VALUES ($1, $2, now())`, mfSurvivor, ufUserDead)

	unfoldAll(t, repo, mfDead)
	var survivor struct {
		Published             bool
		ResourcePublishBanned bool
		CreatorUserID         *int
	}
	testdb.Read(t, db, &survivor, `SELECT published, resource_publish_banned, creator_user_id FROM galgame WHERE id = $1`, mfSurvivor)
	if survivor.Published || survivor.ResourcePublishBanned || survivor.CreatorUserID != nil {
		t.Errorf("survivor kept the old work's flags: %+v", survivor)
	}
}

func TestUnfoldUndoesEveryFoldOfAWork(t *testing.T) {
	db, run := unfoldFixture(t)
	seed(t, db, mfDead, new("sfw"))
	repo := NewFolds(db)
	if _, err := repo.Fold(t.Context(), mfDead, mfSurvivor); err != nil {
		t.Fatalf("fold: %v", err)
	}
	run(`INSERT INTO galgame (id, updated) VALUES ($1, now())`, mfDead)
	run(`INSERT INTO galgame_like (work_id, user_id, updated) VALUES ($1, $2, now())`, mfDead, ufUserDead)
	if _, err := repo.Fold(t.Context(), mfDead, mfSurvivor); err != nil {
		t.Fatalf("second fold: %v", err)
	}

	if reports := unfoldAll(t, repo, mfDead); len(reports) != 2 {
		t.Fatalf("undid %d folds, want 2", len(reports))
	}
	if n := scalar(t, db, `SELECT count(*) FROM galgame_resource WHERE work_id = $1`, mfDead); n != 1 {
		t.Errorf("the first fold's resource stayed on the survivor")
	}
	if n := scalar(t, db, `SELECT count(*) FROM galgame_like WHERE work_id = $1`, mfDead); n != 1 {
		t.Errorf("the second fold's like stayed on the survivor")
	}
	if n := scalar(t, db, `SELECT count(*) FROM galgame WHERE id = $1 AND published`, mfDead); n != 1 {
		t.Errorf("the old work lost published when its snapshot met the second fold's stub")
	}
}

func TestUnfoldFoldsTheSnapshotIntoAStubTheRevivedWorkGot(t *testing.T) {
	db, run := unfoldFixture(t)
	seed(t, db, mfDead, new("sfw"))
	run(`UPDATE galgame SET view = 9, favorite_count = 4, comment_count = 2, original_language = 'ja', release_date = '2020-02-02' WHERE id = $1`, mfDead)
	repo := NewFolds(db)
	if _, err := repo.Fold(t.Context(), mfDead, mfSurvivor); err != nil {
		t.Fatalf("fold: %v", err)
	}
	run(`INSERT INTO galgame (id, view, favorite_count, updated) VALUES ($1, 1, 1, now())`, mfDead)

	unfoldAll(t, repo, mfDead)
	var dead struct {
		View             int
		Published        bool
		FavoriteCount    int
		CommentCount     int
		ContentLimit     *string
		OriginalLanguage *string
		ReleaseDate      *string
	}
	testdb.Read(t, db, &dead, `SELECT view, published, favorite_count, comment_count, content_limit, original_language, release_date::text AS release_date
		FROM galgame WHERE id = $1`, mfDead)
	if dead.View != 10 || !dead.Published || dead.FavoriteCount != 5 || dead.CommentCount != 2 ||
		dead.ContentLimit == nil || *dead.ContentLimit != "sfw" || dead.OriginalLanguage == nil || *dead.OriginalLanguage != "ja" ||
		dead.ReleaseDate == nil || *dead.ReleaseDate != "2020-02-02" {
		t.Errorf("old work = %+v, want the stub and the snapshot folded together, catalog columns kept", dead)
	}
}

const (
	ufU1 = 2_000_350_921
	ufU2 = 2_000_350_922
	ufU3 = 2_000_350_923
)

func seedChain(t *testing.T, db *pgxpool.Pool, run func(string, ...any)) {
	t.Helper()
	b, c, d := mfDead, mfSurvivor, ufFolded
	for _, id := range []int{b, c, d} {
		run(`INSERT INTO galgame (id, updated) VALUES ($1, now())`, id)
	}
	run(`INSERT INTO galgame_quiz (id, user_id, category, type, difficulty, spoiler_level, question, description, content, explanation, hide_galgame, view, answer_count, correct_count, favorite_count, quality_sum, quality_count, comment_count, status_update_time, created, updated)
		VALUES ($1, $2, 'plot', 'single', 3, 'none', 'q', '', '{"options":["a","b"],"answer":1}'::jsonb, '', false, 0, 0, 0, 0, 0, 0, 0, now(), now(), now())`,
		mfQuiz, mfAuthor)
	run(`INSERT INTO galgame_quiz_galgame (quiz_id, work_id) VALUES ($1, $2)`, mfQuiz, b)
	run(`INSERT INTO galgame_like (work_id, user_id, updated) VALUES ($1, $2, now()), ($3, $4, now()), ($5, $6, now())`,
		b, ufU1, b, ufU2, d, ufU1)
	run(`INSERT INTO galgame_contributor (work_id, user_id, first_at, last_at, revision_count, source) VALUES
		($1, $2, '2025-01-01', '2025-01-02', 3, 1), ($3, $4, '2025-01-01', '2025-01-02', 2, 1),
		($5, $6, '2025-01-01', '2025-01-02', 4, 1), ($7, $8, '2025-01-01', '2025-01-02', 5, 1)`,
		b, ufU1, b, ufU3, c, ufU3, d, ufU1)
	run(`INSERT INTO galgame_view_daily (entity_id, day, count) VALUES ($1, $2, 3), ($3, $4, 2), ($5, $6, 7)`, b, ufDay, c, ufDay, d, ufDay)
}

type chainState struct {
	quiz         int
	likes        string
	contributors string
	views        int
}

func stateOf(t *testing.T, db *pgxpool.Pool, work int) chainState {
	t.Helper()
	var s chainState
	s.quiz = scalar(t, db, `SELECT count(*) FROM galgame_quiz_galgame WHERE quiz_id = $1 AND work_id = $2`, mfQuiz, work)
	var likes, contributors []string
	testdb.Read(t, db, &likes, `SELECT user_id::text FROM galgame_like WHERE work_id = $1 ORDER BY user_id`, work)
	testdb.Read(t, db, &contributors, `SELECT user_id::text || ':' || revision_count FROM galgame_contributor WHERE work_id = $1 ORDER BY user_id`, work)
	s.likes = strings.Join(likes, ",")
	s.contributors = strings.Join(contributors, ",")
	s.views = scalar(t, db, `SELECT COALESCE(SUM(count), 0) FROM galgame_view_daily WHERE entity_id = $1 AND day = $2`, work, ufDay)
	return s
}

func TestUnfoldAChainInEitherOrderPutsEveryRowBack(t *testing.T) {
	u1, u2, u3 := strconv.Itoa(ufU1), strconv.Itoa(ufU2), strconv.Itoa(ufU3)
	want := map[int]chainState{
		mfDead:     {quiz: 1, likes: u1 + "," + u2, contributors: u1 + ":3," + u3 + ":2", views: 3},
		mfSurvivor: {contributors: u3 + ":4", views: 2},
		ufFolded:   {likes: u1, contributors: u1 + ":5", views: 7},
	}
	for name, order := range map[string][]int{
		"newest first": {mfSurvivor, mfDead},
		"oldest first": {mfDead, mfSurvivor},
	} {
		t.Run(name, func(t *testing.T) {
			db, run := unfoldFixture(t)
			seedChain(t, db, run)
			repo := NewFolds(db)
			if _, err := repo.Fold(t.Context(), mfDead, mfSurvivor); err != nil {
				t.Fatalf("fold B→C: %v", err)
			}
			if _, err := repo.Fold(t.Context(), mfSurvivor, ufFolded); err != nil {
				t.Fatalf("fold C→D: %v", err)
			}
			if s := stateOf(t, db, ufFolded); s.quiz != 1 || s.views != 12 {
				t.Fatalf("D after both folds = %+v", s)
			}
			for _, id := range order {
				for _, r := range unfoldAll(t, repo, id) {
					if len(r.Problems) != 0 {
						t.Errorf("undo of %d reported %+v", id, r.Problems)
					}
				}
			}
			for work, w := range want {
				if got := stateOf(t, db, work); got != w {
					t.Errorf("work %d = %+v, want %+v", work, got, w)
				}
			}
		})
	}
}

func TestUnfoldKeepsASurvivorRowItCreatedOnceSomeoneChangedIt(t *testing.T) {
	db, run := unfoldFixture(t)
	seed(t, db, mfDead, new("sfw"))
	repo := NewFolds(db)
	if _, err := repo.Fold(t.Context(), mfDead, mfSurvivor); err != nil {
		t.Fatalf("fold: %v", err)
	}
	run(`UPDATE galgame SET resource_publish_banned = true WHERE id = $1`, mfSurvivor)

	unfoldAll(t, repo, mfDead)
	var survivor struct {
		ID                    int
		ResourcePublishBanned bool
		Published             bool
	}
	testdb.Read(t, db, &survivor, `SELECT id, resource_publish_banned, published FROM galgame WHERE id = $1`, mfSurvivor)
	if survivor.ID == 0 || !survivor.ResourcePublishBanned || survivor.Published {
		t.Errorf("survivor = %+v, want it kept with the ban set after the merge, and the old work's published cleared",
			survivor)
	}
}

func TestUnfoldLeavesAFoldedRowOutOnceItsSurvivorCopyIsGone(t *testing.T) {
	db, run := unfoldFixture(t)
	seed(t, db, mfDead, new("sfw"))
	run(`INSERT INTO galgame (id, updated) VALUES ($1, now())`, mfSurvivor)
	run(`INSERT INTO galgame_like (work_id, user_id, updated) VALUES ($1, $2, now()), ($3, $4, now()), ($5, $6, now()), ($7, $8, now())`,
		mfDead, ufUserBoth, mfSurvivor, ufUserBoth, mfDead, ufUserDead, mfSurvivor, ufUserDead)
	repo := NewFolds(db)
	if _, err := repo.Fold(t.Context(), mfDead, mfSurvivor); err != nil {
		t.Fatalf("fold: %v", err)
	}
	run(`DELETE FROM galgame_like WHERE work_id = $1 AND user_id = $2`, mfSurvivor, ufUserDead)

	reports := unfoldAll(t, repo, mfDead)
	if n := scalar(t, db, `SELECT count(*) FROM galgame_like WHERE work_id = $1 AND user_id = $2`, mfDead, ufUserBoth); n != 1 {
		t.Errorf("a like still folded into the survivor's did not come back")
	}
	if n := scalar(t, db, `SELECT count(*) FROM galgame_like WHERE work_id = $1 AND user_id = $2`, mfDead, ufUserDead); n != 0 {
		t.Errorf("a like the user withdrew from the survivor after the merge came back on the old work")
	}
	if len(reports) != 1 || len(reports[0].Problems) != 1 || reports[0].Problems[0].Reason != UnfoldGone {
		t.Errorf("reports = %+v, want the withdrawn like recorded as gone", reports)
	}
}

func TestUnfoldSkipsLedgerRowsOfARetiredTable(t *testing.T) {
	db, run := unfoldFixture(t)
	seedUnfold(t, db, run)
	repo := NewFolds(db)
	counts, err := repo.Fold(t.Context(), mfDead, mfSurvivor)
	if err != nil {
		t.Fatalf("fold: %v", err)
	}
	run(`INSERT INTO galgame_merge_fold_row (fold_id, table_name, action, row_key, before)
		VALUES ($1, 'galgame_favorite', 'moved', '{"id": 1}', NULL), ($2, 'galgame_favorite', 'dropped', '{"id": 2}', '{"id": 2}')`,
		counts.FoldID, counts.FoldID)

	reports := unfoldAll(t, repo, mfDead)
	if len(reports) != 1 || len(reports[0].Problems) != 0 {
		t.Fatalf("reports = %+v", reports)
	}
	if n := scalar(t, db, `SELECT count(*) FROM galgame_like WHERE work_id = $1`, mfDead); n != 2 {
		t.Errorf("likes back on the old work = %d, want 2", n)
	}
}
