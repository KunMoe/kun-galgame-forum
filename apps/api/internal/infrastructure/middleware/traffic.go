package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// Traffic logs one line a minute saying how many requests were answered, how,
// and how long they took; gone are the readers who left before their answer
// was ready. Nothing else in production records any of it.
type Traffic struct {
	mu      sync.Mutex
	status  [6]int
	gone    int
	took    []time.Duration
	longest time.Duration
	slowest string
}

func (t *Traffic) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		start, seen := time.Now(), &statusWriter{ResponseWriter: w}
		next.ServeHTTP(seen, r)
		// A stream is open for as long as its answer is being written, which says
		// nothing about how fast this service is.
		if !strings.HasPrefix(seen.Header().Get("Content-Type"), "text/event-stream") {
			t.count(r, seen.status, time.Since(start))
		}
	})
}

func (t *Traffic) count(r *http.Request, status int, took time.Duration) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if status == 0 {
		status = http.StatusOK
	}
	if status >= http.StatusInternalServerError && errors.Is(r.Context().Err(), context.Canceled) {
		t.gone++
	} else {
		t.status[min(status/100, len(t.status)-1)]++
	}
	if took > t.longest {
		t.longest, t.slowest = took, r.Method+" "+r.URL.Path
	}
	t.took = append(t.took, took)
}

// Start reports every minute until the returned func is called.
func (t *Traffic) Start() (stop func()) {
	done := make(chan struct{})
	go func() {
		tick := time.NewTicker(time.Minute)
		defer tick.Stop()
		for {
			select {
			case <-tick.C:
				t.report()
			case <-done:
				t.report()
				return
			}
		}
	}()
	return func() { close(done) }
}

func (t *Traffic) report() {
	t.mu.Lock()
	status, gone, took, slowest := t.status, t.gone, t.took, t.slowest
	t.status, t.gone, t.took, t.longest = [6]int{}, 0, nil, 0
	t.mu.Unlock()
	if len(took) == 0 {
		return
	}
	slices.Sort(took)
	at := func(percent int) int64 { return took[(len(took)-1)*percent/100].Milliseconds() }
	slog.Info("traffic", "requests", len(took), "2xx", status[2], "3xx", status[3], "4xx", status[4], "5xx", status[5], "gone", gone,
		"p50_ms", at(50), "p95_ms", at(95), "max_ms", at(100), "slowest", slowest)
}
