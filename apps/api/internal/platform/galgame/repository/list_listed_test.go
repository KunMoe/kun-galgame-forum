package repository

import (
	"sync"
	"testing"
	"time"

	"kun-galgame-api/internal/infrastructure/database/testdb"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestListedWorkIDsUsesTheCachedSet(t *testing.T) {
	cached := map[int]struct{}{7: {}}
	repo := &Lists{pool: &pgxpool.Pool{}}
	repo.listed.ids = cached
	repo.listed.ok = true
	repo.listed.at = time.Now()

	var wg sync.WaitGroup
	got := make([]map[int]struct{}, 8)
	for i := range got {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			got[i] = repo.ListedWorkIDs(t.Context())
		}(i)
	}
	wg.Wait()
	got[0][8] = struct{}{}
	for i := range got {
		if _, ok := got[i][7]; !ok {
			t.Errorf("call %d lost the cached id", i)
		}
		if _, ok := got[i][8]; !ok {
			t.Errorf("call %d did not share the cached map", i)
		}
	}
	delete(got[0], 8)
}

func TestListedWorkIDs(t *testing.T) {
	db := testdb.Open(t)

	const base = 2_000_400_000
	listed, bare, hidden, banned := base, base+1, base+2, base+3
	all := []int{listed, bare, hidden, banned}

	cleanup := func() {
		testdb.Exec(t, db, "DELETE FROM galgame_resource WHERE work_id = ANY($1::int[])", all)
		testdb.Exec(t, db, "DELETE FROM galgame WHERE id = ANY($1::int[])", all)
	}
	cleanup()
	defer cleanup()

	seed(t, db, listed, nil)
	testdb.Exec(t, db, `INSERT INTO galgame (id, updated, published) VALUES ($1, now(), $2)`, bare, true)
	seed(t, db, hidden, nil)
	testdb.Exec(t, db, "UPDATE galgame SET catalog_rendered = false WHERE id = $1", hidden)
	seed(t, db, banned, nil)
	testdb.Exec(t, db, "UPDATE galgame SET published = false WHERE id = $1", banned)

	repo := NewLists(db)
	set := repo.ListedWorkIDs(t.Context())
	if _, ok := set[listed]; !ok {
		t.Error("a published, rendered work with a resource is listed")
	}
	for _, id := range []int{bare, hidden, banned} {
		if _, ok := set[id]; ok {
			t.Errorf("work %d is listed", id)
		}
	}

	again := repo.ListedWorkIDs(t.Context())
	if _, ok := again[listed]; !ok {
		t.Error("cached set lost the listed work")
	}

	testdb.Exec(t, db, `INSERT INTO galgame_resource (work_id, user_id, platform, language, type, updated)
		VALUES ($1, 1, 'windows', 'ja', 'game', now())`, bare)
	if _, ok := repo.ListedWorkIDs(t.Context())[bare]; ok {
		t.Error("a resource published inside the ttl showed up immediately")
	}

	repo.listed.mu.Lock()
	repo.listed.at = time.Now().Add(-listedWorkTTL - time.Second)
	repo.listed.mu.Unlock()
	if _, ok := repo.ListedWorkIDs(t.Context())[bare]; !ok {
		t.Error("the set did not reload after the ttl")
	}
}
