package repository

import (
	"context"
	"testing"

	"kun-galgame-api/internal/infrastructure/database/testdb"
)

func TestTopWorksSkipsWorksCatalogWillNotRender(t *testing.T) {
	db := testdb.Open(t)
	const listed, unlisted = 2_000_330_000, 2_000_330_001
	cleanup := func() { testdb.Exec(t, db, "DELETE FROM galgame WHERE id IN ($1, $2)", listed, unlisted) }
	cleanup()
	t.Cleanup(cleanup)
	testdb.Exec(t, db, `INSERT INTO galgame (id, published, content_limit, view, catalog_rendered, created, updated)
		VALUES ($1, true, 'sfw', 2000000000, true, now(), now()), ($2, true, 'sfw', 2000000001, false, now(), now())`, listed, unlisted)

	rows, err := NewRankingRepository(db, noVotes).TopWorks(t.Context(), "views", true, true, true, 2, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.ID == unlisted {
			t.Fatalf("the top views ranking holds a work catalog will not render: %v", rows)
		}
	}
	if len(rows) == 0 || rows[0].ID != listed {
		t.Errorf("rows = %v, want %d first", rows, listed)
	}
}

func TestTopWorksSFWFailsClosedOnUnsyncedVerdict(t *testing.T) {
	db := testdb.Open(t)
	const safe, unsynced = 2_000_331_000, 2_000_331_001
	cleanup := func() { testdb.Exec(t, db, "DELETE FROM galgame WHERE id IN ($1, $2)", safe, unsynced) }
	cleanup()
	t.Cleanup(cleanup)
	testdb.Exec(t, db, `INSERT INTO galgame (id, published, content_limit, view, catalog_rendered, created, updated)
		VALUES ($1, true, 'sfw', 2000000000, true, now(), now()), ($2, true, NULL, 2000000002, true, now(), now())`, safe, unsynced)

	rows, err := NewRankingRepository(db, noVotes).TopWorks(t.Context(), "views", false, true, true, 2, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.ID == unsynced {
			t.Fatalf("an SFW ranking holds a work without a verdict: %v", rows)
		}
	}
	if len(rows) == 0 || rows[0].ID != safe {
		t.Errorf("rows = %v, want %d first", rows, safe)
	}
}

func TestTopWorksLeavesOutOtherOriginalLanguages(t *testing.T) {
	db := testdb.Open(t)
	const japanese, english, chinese, unsynced = 2_000_332_000, 2_000_332_001, 2_000_332_002, 2_000_332_003
	ids := []int{japanese, english, chinese, unsynced}
	cleanup := func() { testdb.Exec(t, db, "DELETE FROM galgame WHERE id = ANY($1)", ids) }
	cleanup()
	t.Cleanup(cleanup)
	testdb.Exec(t, db, `INSERT INTO galgame (id, published, content_limit, view, catalog_rendered, original_language, created, updated)
		VALUES ($1, true, 'sfw', 2000000000, true, 'ja', now(), now()), ($2, true, 'sfw', 2000000003, true, 'en', now(), now()),
		       ($3, true, 'sfw', 2000000002, true, 'zh-Hant', now(), now()), ($4, true, 'sfw', 2000000001, true, NULL, now(), now())`,
		japanese, english, chinese, unsynced)

	got := func(includeAll bool) []int {
		rows, err := NewRankingRepository(db, noVotes).TopWorks(t.Context(), "views", true, true, includeAll, 4, nil)
		if err != nil {
			t.Fatal(err)
		}
		out := make([]int, len(rows))
		for i, r := range rows {
			out[i] = r.ID
		}
		return out
	}
	if rows := got(false); len(rows) < 3 || rows[0] != chinese || rows[1] != unsynced || rows[2] != japanese {
		t.Errorf("default ranking = %v, want %d, %d, %d first", rows, chinese, unsynced, japanese)
	}
	if rows := got(true); len(rows) == 0 || rows[0] != english {
		t.Errorf("every-language ranking = %v, want %d first", rows, english)
	}
}

func TestTopUsersByResourcesSkipsWorksCatalogWillNotRender(t *testing.T) {
	db := testdb.Open(t)
	const uploader, listed, unlisted = 2_000_333_999, 2_000_333_000, 2_000_333_001
	cleanup := func() {
		testdb.Exec(t, db, "DELETE FROM galgame_resource WHERE user_id = $1", uploader)
		testdb.Exec(t, db, "DELETE FROM galgame WHERE id IN ($1, $2)", listed, unlisted)
	}
	cleanup()
	t.Cleanup(cleanup)
	testdb.Exec(t, db, `INSERT INTO galgame (id, published, catalog_rendered, created, updated)
		VALUES ($1, true, true, now(), now()), ($2, true, false, now(), now())`, listed, unlisted)
	testdb.Exec(t, db, `INSERT INTO galgame_resource (work_id, user_id, status, updated)
		SELECT CASE WHEN n = 1 THEN $1::int ELSE $2::int END, $3, 0, now() FROM generate_series(1, 3) n`, listed, unlisted, uploader)

	value := func() float64 {
		t.Helper()
		rows, err := NewRankingRepository(db, noVotes).TopUsers(t.Context(), "resources", 1_000_000)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range rows {
			if r.ID == uploader {
				return r.Value
			}
		}
		return 0
	}
	if v := value(); v != 1 {
		t.Errorf("resources = %v, want 1: the two on an unlisted work do not count", v)
	}
	testdb.Exec(t, db, "UPDATE galgame SET catalog_rendered = true WHERE id = $1", unlisted)
	if v := value(); v != 3 {
		t.Errorf("restored resources = %v, want 3", v)
	}
}

func noVotes(context.Context) float64 { return 0 }
