package client

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

type filterOrigin struct {
	mu     sync.Mutex
	status int
	reqs   []*http.Request
	bodies []string
}

func (o *filterOrigin) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	o.mu.Lock()
	o.reqs = append(o.reqs, r)
	o.bodies = append(o.bodies, string(raw))
	status := o.status
	o.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if status != http.StatusOK {
		_, _ = w.Write([]byte(`{"code":"VALIDATION_FAILED","title":"Unprocessable Entity","status":422,"detail":"the filter is not a valid tree."}`))
		return
	}
	_, _ = w.Write([]byte(`{"object":"list","items":[{"object":"work","id":"7","display_name":"x"}],"total":31,"total_relation":"eq"}`))
}

func newFilterFixture(t *testing.T) (*GalgameClient, *filterOrigin) {
	t.Helper()
	o := &filterOrigin{status: http.StatusOK}
	srv := httptest.NewServer(o)
	t.Cleanup(srv.Close)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	return New(srv.URL, "nmk_test", "").WithRedis(rdb), o
}

func TestCatalogWorksFilterSearchPostsTreeInPageMode(t *testing.T) {
	c, o := newFilterFixture(t)
	q := url.Values{"page": {"3"}, "limit": {"24"}, "include": {"names,covers,refs,labels"}, "sort": {"popularity"}}
	tree := WorksFilter{Or: []WorksFilter{{TagID: "3"}, {TagTree: "4"}}}
	page, appErr := c.CatalogWorksFilterSearch(context.Background(), q, tree)
	if appErr != nil {
		t.Fatal(appErr)
	}
	if page.Total != 31 || len(page.Items) != 1 || page.Items[0].ID != 7 {
		t.Fatalf("page %+v", page)
	}
	r := o.reqs[0]
	if r.Method != http.MethodPost || r.URL.Path != "/v2/catalog/works/search" {
		t.Fatalf("%s %s", r.Method, r.URL.Path)
	}
	got := r.URL.Query()
	if got.Get("page") != "3" || got.Has("cursor") {
		t.Fatalf("page mode is the one promised a total, query %v", got)
	}
	if got.Get("include") != "titles,covers,refs,companies" || got.Get("include_total") != "true" {
		t.Fatalf("v1 include tokens not rewritten: %v", got)
	}
	if r.Header.Get("Authorization") != "Bearer nmk_test" || r.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("headers %v", r.Header)
	}
	if want := `{"filter":{"or":[{"tag_id":"3"},{"tag_tree":"4"}]}}`; o.bodies[0] != want {
		t.Fatalf("body %s want %s", o.bodies[0], want)
	}
}

func TestCatalogWorksFilterSearchCachesPerBody(t *testing.T) {
	c, o := newFilterFixture(t)
	q := url.Values{"limit": {"24"}}
	a := WorksFilter{TagID: "3"}
	for range 2 {
		if _, appErr := c.CatalogWorksFilterSearch(context.Background(), q, a); appErr != nil {
			t.Fatal(appErr)
		}
	}
	if len(o.reqs) != 1 {
		t.Fatalf("the same query and tree reached catalog %d times", len(o.reqs))
	}
	if _, appErr := c.CatalogWorksFilterSearch(context.Background(), q, WorksFilter{TagID: "4"}); appErr != nil {
		t.Fatal(appErr)
	}
	if len(o.reqs) != 2 {
		t.Fatal("another tree was served from the first tree's cache entry")
	}
}

func TestCatalogWorksFilterSearchProblemIsNotCached(t *testing.T) {
	c, o := newFilterFixture(t)
	o.status = http.StatusUnprocessableEntity
	q := url.Values{"limit": {"24"}}
	for range 2 {
		_, appErr := c.CatalogWorksFilterSearch(context.Background(), q, WorksFilter{TagID: "3"})
		if appErr == nil || appErr.StatusCode != http.StatusUnprocessableEntity {
			t.Fatalf("appErr %+v", appErr)
		}
	}
	if len(o.reqs) != 2 {
		t.Fatalf("a 422 was cached: %d requests", len(o.reqs))
	}
}
