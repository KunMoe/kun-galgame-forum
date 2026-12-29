package app

import (
	"context"
	"net/http"
	"sync"
	"testing"

	"kun-galgame-api/pkg/catalogclient"
)

// fakeTagBlocks is the blocked-tags part of the catalog's user plane. The fakes
// lacked it until 2026-12-29, and a runtime assertion hid that: every tag block
// operation answered 503 in tests and none of them was tried.
type fakeTagBlocks struct {
	mu   sync.Mutex
	rows []catalogclient.TagBlock
}

func (f *fakeTagBlocks) MyTagBlocks(context.Context, string) ([]catalogclient.TagBlock, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]catalogclient.TagBlock(nil), f.rows...), nil
}

func (f *fakeTagBlocks) MyTagBlock(_ context.Context, _ string, id int64) (*catalogclient.TagBlock, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, b := range f.rows {
		if b.TagID == id {
			return &b, nil
		}
	}
	return nil, nil
}

func (f *fakeTagBlocks) PutTagBlock(_ context.Context, _ string, id int64, mode string) (*catalogclient.TagBlock, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b := catalogclient.TagBlock{TagID: id, Mode: mode, CreatedAt: "2026-12-29T00:00:00Z"}
	for i := range f.rows {
		if f.rows[i].TagID == id {
			f.rows[i] = b
			return &b, nil
		}
	}
	f.rows = append(f.rows, b)
	return &b, nil
}

func (f *fakeTagBlocks) DeleteTagBlock(_ context.Context, _ string, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := range f.rows {
		if f.rows[i].TagID == id {
			f.rows = append(f.rows[:i], f.rows[i+1:]...)
			return nil
		}
	}
	return catalogclient.ErrNotFound
}

func TestV1TagBlocks(t *testing.T) {
	f := newG6Fix(t)
	const path, spec = "/api/v1/me/blocked-tags/77", "/me/blocked-tags/{tag_id}"
	want := func(method, target, specPath string, body any, status int) map[string]any {
		t.Helper()
		resp, got := f.call(t, method, target, specPath, "sess-alice", "", body)
		if resp.StatusCode != status {
			t.Fatalf("%s %s answered %d, want %d: %+v", method, target, resp.StatusCode, status, got)
		}
		return got
	}
	want(http.MethodGet, path, spec, nil, http.StatusNotFound)
	if got := want(http.MethodPut, path, spec, nil, http.StatusOK); got["mode"] != "tree" {
		t.Errorf("a block without a body reads %+v, want the whole tree", got)
	}
	if got := want(http.MethodPut, path, spec, map[string]any{"mode": "exact"}, http.StatusOK); got["mode"] != "exact" {
		t.Errorf("mode kept %+v", got)
	}
	list := want(http.MethodGet, "/api/v1/me/blocked-tags", "/me/blocked-tags", nil, http.StatusOK)
	if items, _ := list["items"].([]any); len(items) != 1 {
		t.Errorf("blocks %+v", list)
	}
	want(http.MethodDelete, path, spec, nil, http.StatusNoContent)
	want(http.MethodDelete, path, spec, nil, http.StatusNotFound)
}
