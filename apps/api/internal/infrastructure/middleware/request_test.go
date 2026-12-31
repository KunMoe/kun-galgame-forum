package middleware

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kun-galgame-api/pkg/problem"
)

func refuseWith(w http.ResponseWriter, _ *http.Request, status int) { w.WriteHeader(status) }

func TestAWriteOutlivesItsCallerAndAReadDoesNot(t *testing.T) {
	for method, survives := range map[string]bool{
		http.MethodGet: false, http.MethodHead: false, http.MethodPost: true, http.MethodPatch: true, http.MethodDelete: true,
	} {
		ctx, hangUp := context.WithCancel(t.Context())
		var after error
		h := Request(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			hangUp()
			after = r.Context().Err()
		}))
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, method, "/", nil))
		if (after == nil) != survives {
			t.Errorf("%s: context after the caller left = %v, want it to survive = %v", method, after, survives)
		}
	}
}

func TestRequestKeepsOneIDForTheWholeRequest(t *testing.T) {
	var first, second string
	h := Request(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		first, second = problem.RequestID(r.Context()), problem.RequestID(r.Context())
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	if first != second || !problem.ValidRequestID(first) {
		t.Errorf("request ids %q and %q, want one valid id", first, second)
	}
}

func TestRecoverAnswersOnlyAnUnstartedResponse(t *testing.T) {
	for _, c := range []struct {
		name    string
		started bool
		want    int
	}{{"before the answer", false, http.StatusInternalServerError}, {"after it started", true, http.StatusCreated}} {
		h := Recover(refuseWith)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if c.started {
				w.WriteHeader(http.StatusCreated)
			}
			panic("boom")
		}))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Code != c.want {
			t.Errorf("%s: status %d, want %d", c.name, rec.Code, c.want)
		}
	}
}

func TestLimitBodyRefusesBeforeTheHandler(t *testing.T) {
	const limit = 8
	for _, c := range []struct {
		name, body string
		chunked    bool
		want       int
	}{
		{"fits", "12345678", false, http.StatusOK},
		{"declared too long", "123456789", false, http.StatusRequestEntityTooLarge},
		{"chunked fits", "12345678", true, http.StatusOK},
		{"chunked too long", "123456789", true, http.StatusRequestEntityTooLarge},
	} {
		var got string
		h := LimitBody(limit, refuseWith)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			got = string(b)
		}))
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(c.body))
		if c.chunked {
			req.ContentLength = -1
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want || (c.want == http.StatusOK && got != c.body) {
			t.Errorf("%s: status %d body %q, want %d", c.name, rec.Code, got, c.want)
		}
	}
}

func TestClientIPIsTrustedOnlyFromAPrivatePeer(t *testing.T) {
	for _, c := range []struct{ peer, forwarded, want string }{
		{"10.0.1.4:80", "203.0.113.9", "203.0.113.9"},
		{"[::ffff:10.0.1.4]:80", "203.0.113.9", "203.0.113.9"},
		{"127.0.0.1:80", " 2001:db8::1 ", "2001:db8::1"},
		{"198.51.100.2:80", "203.0.113.9", "198.51.100.2"},
		{"10.0.1.4:80", "", "10.0.1.4"},
		{"10.0.1.4:80", "203.0.113.9, 10.0.0.1", "10.0.1.4"},
	} {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.RemoteAddr = c.peer
		r.Header.Set("CF-Connecting-IP", c.forwarded)
		if got := ClientIP(r); got != c.want {
			t.Errorf("ClientIP(%q, %q) = %q, want %q", c.peer, c.forwarded, got, c.want)
		}
	}
}
