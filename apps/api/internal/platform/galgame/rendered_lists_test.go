package galgame

import (
	"testing"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/infrastructure/database/testdb"
	ratingRepo "kun-galgame-api/internal/platform/galgame/rating/repository"
	"kun-galgame-api/internal/platform/galgame/repository"
	resourceRepo "kun-galgame-api/internal/platform/galgame/resource/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

func seedRenderedPair(t *testing.T, db *pgxpool.Pool, base, owner int) (listed, unlisted int) {
	t.Helper()
	listed, unlisted = base, base+1
	cleanup := func() {
		testdb.Exec(t, db, "DELETE FROM galgame_rating WHERE work_id IN ($1, $2)", listed, unlisted)
		testdb.Exec(t, db, "DELETE FROM galgame_resource WHERE work_id IN ($1, $2)", listed, unlisted)
		testdb.Exec(t, db, "DELETE FROM galgame WHERE id IN ($1, $2)", listed, unlisted)
	}
	cleanup()
	t.Cleanup(cleanup)
	for _, id := range []int{listed, unlisted} {
		seed(t, db, id, new("sfw"))
		testdb.Exec(t, db, `UPDATE galgame SET creator_user_id = $1 WHERE id = $2`, owner, id)
		testdb.Exec(t, db, `INSERT INTO galgame_rating (id, work_id, user_id, overall, recommend, updated)
			VALUES (nextval('galgame_rating_id_seq'), $1, $2, 7, 'yes', now())`, id, owner)
	}
	testdb.Exec(t, db, "UPDATE galgame_resource SET user_id = $1 WHERE work_id IN ($2, $3)", owner, listed, unlisted)
	testdb.Exec(t, db, "UPDATE galgame SET catalog_rendered = false WHERE id = $1", unlisted)
	return listed, unlisted
}

func TestListsSkipWorksCatalogWillNotRender(t *testing.T) {
	db := testdb.Open(t)
	const owner = 2_000_320_999
	listed, _ := seedRenderedPair(t, db, 2_000_320_000, owner)

	if total, err := repository.NewWorks(db).CountPublishedBy(t.Context(), owner); err != nil || total != 1 {
		t.Errorf("creator's works = %d (%v), want only %d", total, err, listed)
	}
	if n, err := repository.NewWorks(db).CountPublishedBySince(t.Context(), owner, time.Now().Add(-time.Hour)); err != nil || n != 1 {
		t.Errorf("published today = %d (%v), want only the listed work", n, err)
	}

	for _, sfw := range []bool{false, true} {
		counts, err := resourceRepo.NewStore(db).AuthorCounts(t.Context(), resourceRepo.ListFilter{UploaderID: owner, IncludeNSFW: !sfw})
		if err != nil {
			t.Fatal(err)
		}
		if len(counts) != 1 || counts[owner] != 1 {
			t.Errorf("resources (sfw=%v) = %v, want only the listed work's", sfw, counts)
		}

		ratings, total, err := ratingRepo.NewStore(db).List(t.Context(), ratingRepo.Query{AuthorID: owner, SFWOnly: sfw, Limit: 10})
		if err != nil {
			t.Fatal(err)
		}
		if total != 1 || len(ratings) != 1 || ratings[0].WorkID != listed {
			t.Errorf("ratings (sfw=%v) = %d rows (total %d), want only the listed work's", sfw, len(ratings), total)
		}
	}
}

func seed(t *testing.T, db database.Conn, id int, contentLimit *string) {
	t.Helper()
	testdb.Exec(t, db, `INSERT INTO galgame (id, updated, published, content_limit) VALUES ($1, now(), true, $2)`, id, contentLimit)
	testdb.Exec(t, db, `INSERT INTO galgame_resource (work_id, user_id, platform, language, type, updated)
		VALUES ($1, 1, 'windows', 'ja', 'game', now())`, id)
}
