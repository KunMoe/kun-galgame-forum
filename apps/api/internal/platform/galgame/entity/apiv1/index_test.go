package apiv1

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"kun-galgame-api/internal/infrastructure/httpapi/repr"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 400 {
		if ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("never: %s", what)
}

func TestIndexOutlivesTheReaderWhoStartedIt(t *testing.T) {
	var x index[int]
	var builds atomic.Int32
	started, release := make(chan struct{}), make(chan struct{})
	build := func(ctx context.Context) ([]int, error) {
		if builds.Add(1) == 1 {
			close(started)
		}
		<-release
		return []int{1, 2, 3}, ctx.Err()
	}
	first, leave := context.WithCancel(t.Context())
	left := make(chan error, 1)
	go func() {
		_, err := x.get(first, time.Hour, build)
		left <- err
	}()
	<-started
	waiting := make(chan []int, 1)
	go func() {
		rows, _ := x.get(t.Context(), time.Hour, build)
		waiting <- rows
	}()
	leave()
	if err := <-left; !errors.Is(err, context.Canceled) {
		t.Errorf("the reader who left got %v", err)
	}
	close(release)
	if rows := <-waiting; !slices.Equal(rows, []int{1, 2, 3}) || builds.Load() != 1 {
		t.Errorf("the reader who stayed got %v after %d builds, want the one build's rows", rows, builds.Load())
	}
}

func TestIndexFailureReachesEveryReaderAndIsRetried(t *testing.T) {
	var x index[int]
	down := errors.New("down")
	if _, err := x.get(t.Context(), time.Hour, func(context.Context) ([]int, error) { return nil, down }); !errors.Is(err, down) {
		t.Errorf("first build: %v", err)
	}
	rows, err := x.get(t.Context(), time.Hour, func(context.Context) ([]int, error) { return []int{7}, nil })
	if err != nil || !slices.Equal(rows, []int{7}) {
		t.Errorf("after the outage: %v %v", rows, err)
	}
}

func TestIndexStartsFromTheLastServersRows(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	nsfw := true
	old := []SeriesSummary{{
		Object: "series", ID: "608", CatalogName: repr.CatalogName{DisplayName: "神楽黎明記"}, HasNSFWWorks: &nsfw,
		CatalogWorkCount: 27, ListedWorkCount: 9,
		SampleWorks: []SeriesSampleWork{{WorkRef: repr.WorkRef{Object: "galgame", ID: "42"}, Banner: &repr.Image{Hash: "ab"}}},
	}}
	before := index[SeriesSummary]{rdb: rdb, name: "series"}
	if _, err := before.get(t.Context(), time.Hour, func(context.Context) ([]SeriesSummary, error) { return old, nil }); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the snapshot is saved", func() bool { return rdb.Exists(t.Context(), before.key()).Val() == 1 })

	after := index[SeriesSummary]{rdb: rdb, name: "series"}
	release := make(chan struct{})
	build := func(context.Context) ([]SeriesSummary, error) {
		<-release
		return []SeriesSummary{{ID: "1"}}, nil
	}
	got, err := after.get(t.Context(), time.Hour, build)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := json.Marshal(old)
	if have, _ := json.Marshal(got); string(have) != string(want) {
		t.Errorf("a restarted server answered\n%s\nwant what the last one did\n%s", have, want)
	}
	close(release)
	waitFor(t, "the old rows are replaced", func() bool {
		rows, _ := after.get(t.Context(), time.Hour, build)
		return len(rows) == 1 && rows[0].ID == "1"
	})
}
