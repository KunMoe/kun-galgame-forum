package app

import (
	"encoding/json"
	"net/http"
	"testing"

	"kun-galgame-api/internal/platform/galgame/client"
)

func lastFilter(t *testing.T, f *g5Fix) string {
	t.Helper()
	if len(f.cat.filtered) == 0 {
		t.Fatal("library-works did not send a filter tree")
	}
	raw, err := json.Marshal(f.cat.filtered[len(f.cat.filtered)-1])
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestV1LibraryWorksPlainFiltersStayOnGet(t *testing.T) {
	f := newG5Fix(t)
	resp, body := f.get(t, "/api/v1/library-works?tag_ids=1,2&company_id=9&exclude_tag_ids=5&released_from=2020", "/library-works")
	geStatus(t, resp, body, http.StatusOK, "")
	if len(f.cat.filtered) != 0 {
		t.Fatalf("filters the GET can say went to the filter search: %+v", f.cat.filtered)
	}
	last := f.cat.searched[len(f.cat.searched)-1]
	if last.Get("tag_id") != "1,2" || last.Get("company_id") != "9" || last.Get("exclude_tag_id") != "5" {
		t.Fatalf("query %v", last)
	}
}

func TestV1LibraryWorksAdvancedFiltersBuildTree(t *testing.T) {
	f := newG5Fix(t)
	resp, body := f.get(t, "/api/v1/library-works?tag_ids=1&company_id=9&any_tag_ids=3,4&none_tag_ids=5"+
		"&company_ids=7,8&platforms=win,ps4&original_languages=zh-hans&min_playtime_minutes=600&max_playtime_minutes=1200&page=2",
		"/library-works")
	geStatus(t, resp, body, http.StatusOK, "")
	want := `{"and":[` +
		`{"or":[{"tag_id":"3"},{"tag_id":"4"}]},` +
		`{"not":{"tag_id":"5"}},` +
		`{"or":[{"company_id":"7"},{"company_id":"8"}]},` +
		`{"or":[{"platform":"win"},{"platform":"ps4"}]},` +
		`{"olang":"zh-Hans"},` +
		`{"playtime_min":600},{"playtime_max":1200}]}`
	if got := lastFilter(t, f); got != want {
		t.Fatalf("tree\n got %s\nwant %s", got, want)
	}
	last := f.cat.searched[len(f.cat.searched)-1]
	if last.Get("tag_id") != "1" || last.Get("company_id") != "9" || last.Get("page") != "2" {
		t.Fatalf("the GET's own filters and the page belong in the query: %v", last)
	}
	if last.Get("olang") != "ja,zh,zh-Hans,zh-Hant" || last.Get("facets") != client.EntityFacets {
		t.Fatalf("the language gate and facets must ride along: %v", last)
	}
}

func TestV1LibraryWorksTagDescendantsMoveTagsIntoTree(t *testing.T) {
	f := newG5Fix(t)
	resp, body := f.get(t, "/api/v1/library-works?tag_ids=1,2&none_tag_ids=5,6&include_tag_descendants=true", "/library-works")
	geStatus(t, resp, body, http.StatusOK, "")
	want := `{"and":[{"tag_tree":"1"},{"tag_tree":"2"},{"not":{"or":[{"tag_tree":"5"},{"tag_tree":"6"}]}}]}`
	if got := lastFilter(t, f); got != want {
		t.Fatalf("tree\n got %s\nwant %s", got, want)
	}
	if last := f.cat.searched[len(f.cat.searched)-1]; last.Has("tag_id") {
		t.Fatalf("tag_id=%q would drop the descendants the tree lets in", last.Get("tag_id"))
	}
}

func TestV1LibraryWorksAdvancedFilterRejects(t *testing.T) {
	f := newG5Fix(t)
	resp, body := f.get(t, "/api/v1/library-works?min_playtime_minutes=600&max_playtime_minutes=60", "/library-works")
	geStatus(t, resp, body, http.StatusBadRequest, "INVALID_PARAMETER")
	resp, body = f.get(t, "/api/v1/library-works?original_languages=fr", "/library-works")
	geStatus(t, resp, body, http.StatusBadRequest, "UNKNOWN_ENUM_VALUE")
	resp, body = f.get(t, "/api/v1/library-works?platforms=windows", "/library-works")
	geStatus(t, resp, body, http.StatusBadRequest, "UNKNOWN_ENUM_VALUE")
	if len(f.cat.filtered) != 0 {
		t.Fatalf("a rejected request reached catalog: %+v", f.cat.filtered)
	}
	f.cat.fail.Store(true)
	resp, body = f.get(t, "/api/v1/library-works?any_tag_ids=3,4", "/library-works")
	geStatus(t, resp, body, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE")
}
