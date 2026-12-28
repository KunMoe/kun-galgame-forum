package client

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type memberStub struct {
	calls atomic.Int32
	fail  atomic.Bool
	delay time.Duration
}

func (m *memberStub) client(t *testing.T) *GalgameClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.calls.Add(1)
		time.Sleep(m.delay)
		if m.fail.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		body := `{"items":[{"id":"3"},{"id":"1"}],"next_cursor":"c2"}`
		if r.URL.Query().Get("cursor") == "c2" {
			body = `{"items":[{"id":"2"}],"next_cursor":null}`
		}
		_, _ = fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return New(srv.URL, "nm_test_key", "")
}

func tag(id string) url.Values { return url.Values{"tag_id": {id}} }

func TestAnEntitysMembersAreWalkedOnce(t *testing.T) {
	stub := &memberStub{}
	c := stub.client(t)
	for range 3 {
		ids, err := c.CatalogMemberWorkIDs(t.Context(), tag("5"), true, 200)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(ids, []int{3, 1, 2}) {
			t.Fatalf("ids = %v, want the walk's own order", ids)
		}
		slices.Sort(ids)
	}
	if got := stub.calls.Load(); got != 2 {
		t.Errorf("catalog got %d requests, want the two pages of one walk", got)
	}
}

func TestReadersOfDifferentListsDoNotShareAWalk(t *testing.T) {
	stub := &memberStub{}
	c := stub.client(t)
	read := func(q url.Values, sfw bool, pageCap int) {
		if _, err := c.CatalogMemberWorkIDs(t.Context(), q, sfw, pageCap); err != nil {
			t.Fatal(err)
		}
	}
	read(tag("5"), true, 200)
	read(tag("5"), false, 200)
	read(tag("6"), true, 200)
	read(url.Values{"tag_id": {"5"}, "sort": {"released_asc"}}, true, 200)
	read(tag("5"), true, 1)
	if got := stub.calls.Load(); got != 9 {
		t.Errorf("catalog got %d requests, want 9: four walks of two pages and one cut at a page", got)
	}
}

func TestReadersAtOnceShareAWalkAndOneLeavingDoesNotEndIt(t *testing.T) {
	stub := &memberStub{delay: 50 * time.Millisecond}
	c := stub.client(t)
	first, leave := context.WithCancel(t.Context())
	var wg sync.WaitGroup
	for i := range 8 {
		ctx := t.Context()
		if i == 0 {
			ctx = first
		}
		wg.Go(func() {
			if _, err := c.CatalogMemberWorkIDs(ctx, tag("5"), true, 200); err != nil {
				t.Error(err)
			}
		})
	}
	time.Sleep(10 * time.Millisecond)
	leave()
	wg.Wait()
	if got := stub.calls.Load(); got != 2 {
		t.Errorf("catalog got %d requests, want the two pages of one walk", got)
	}
}

func TestAFailedWalkIsNotRemembered(t *testing.T) {
	stub := &memberStub{}
	c := stub.client(t)
	stub.fail.Store(true)
	if _, err := c.CatalogMemberWorkIDs(t.Context(), tag("5"), true, 200); err == nil {
		t.Fatal("a catalog that is down answered a list")
	}
	stub.fail.Store(false)
	ids, err := c.CatalogMemberWorkIDs(t.Context(), tag("5"), true, 200)
	if err != nil || len(ids) != 3 {
		t.Fatalf("ids %v, err %v; want the list once catalog is back", ids, err)
	}
}

func TestTheMemberCacheStaysUnderItsCeiling(t *testing.T) {
	var m memberCache
	big := make([]CatalogRollupMember, memberCacheMaxMembers/2)
	for i := range 5 {
		m.put(fmt.Sprint(i), big)
		if m.held > memberCacheMaxMembers {
			t.Fatalf("holds %d members, ceiling %d", m.held, memberCacheMaxMembers)
		}
	}
	m.put("4", big[:1])
	if members, ok := m.get("4"); !ok || len(members) != 1 {
		t.Errorf("the newest list is %d long, want 1", len(members))
	}
	if want := len(big) + 1; m.held > want {
		t.Errorf("replacing a list left %d counted, want at most %d", m.held, want)
	}
}
