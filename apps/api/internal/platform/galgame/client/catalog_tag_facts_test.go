package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestTagFactsForgetAFailedRead(t *testing.T) {
	var reads atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reads.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"7","display_name":"x","is_sexual":true,"descendant_count":3}`))
	}))
	defer srv.Close()
	c := New(srv.URL, "k", "")

	left, leave := context.WithCancel(t.Context())
	leave()
	if got := c.CatalogTagFacts(left, []int{7}); len(got) != 0 {
		t.Fatalf("a reader who left got %v", got)
	}
	for range 2 {
		if got := c.CatalogTagFacts(t.Context(), []int{7}); !got[7].Sexual || got[7].DescendantCount != 3 {
			t.Errorf("the next reader got %+v, want the sexual tag's facts", got)
		}
	}
	if reads.Load() != 1 {
		t.Errorf("%d reads, want one: the good answer is kept", reads.Load())
	}
}
