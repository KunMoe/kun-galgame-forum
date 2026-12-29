package middleware

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"runtime/debug"
	"strings"

	"kun-galgame-api/pkg/problem"
)

// Request names the request for the logs, and lets a write finish when its
// caller hangs up: fasthttp never cancelled one, and the writes here span this
// database and other services with no way to resume halfway.
func Request(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			ctx = context.WithoutCancel(ctx)
		}
		next.ServeHTTP(w, r.WithContext(problem.WithRequestID(ctx, r.Header.Get(problem.HeaderRequestID))))
	})
}

// Refusal answers a request the router or a middleware turned away.
type Refusal func(w http.ResponseWriter, r *http.Request, status int)

// Recover answers a panic with refuse, unless the response already started.
func Recover(refuse Refusal) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			seen := &statusWriter{ResponseWriter: w}
			defer func() {
				v := recover()
				if v == nil {
					return
				}
				if v == http.ErrAbortHandler {
					panic(v)
				}
				slog.Error("panic", "error", v, "method", r.Method, "path", r.URL.Path,
					"request_id", problem.RequestID(r.Context()), "stack", string(debug.Stack()))
				if seen.status == 0 {
					refuse(w, r, http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(seen, r)
		})
	}
}

// LimitBody refuses a body over limit before anything reads it. A body whose
// length the caller did not say is read here, so that it is refused the same way.
func LimitBody(limit int64, refuse Refusal) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.ContentLength > limit {
				refuse(w, r, http.StatusRequestEntityTooLarge)
				return
			}
			if r.ContentLength < 0 {
				body, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
				if err != nil {
					refuse(w, r, http.StatusBadRequest)
					return
				}
				if int64(len(body)) > limit {
					refuse(w, r, http.StatusRequestEntityTooLarge)
					return
				}
				r.Body, r.ContentLength = io.NopCloser(bytes.NewReader(body)), int64(len(body))
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ClientIP is the visitor's address. Cloudflare names it in CF-Connecting-IP,
// which is believed only from a private peer: a client that reaches the API
// directly cannot name its own address.
func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	peer, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	if peer = peer.Unmap(); peer.IsPrivate() || peer.IsLoopback() {
		if ip, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get("CF-Connecting-IP"))); err == nil {
			return ip.String()
		}
	}
	return host
}

// statusWriter remembers the first status, and drops a second one: huma answers
// again, with 499, when the reader leaves while the body is being written.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
		w.ResponseWriter.WriteHeader(status)
	}
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
