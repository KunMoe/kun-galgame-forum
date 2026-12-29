// Package relay serves another NextMoe service from this site's origin, in the
// caller's own name.
package relay

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/middleware"
	"kun-galgame-api/pkg/problem"
)

const (
	responseLimit = 8 << 20
	waitLimit     = 30 * time.Second
)

var (
	errUnconfigured  = errors.New("relay: this deployment has no such service")
	errResponseLarge = errors.New("relay: response larger than the relay accepts")
)

var (
	requestHeaders  = []string{"Content-Type", "Idempotency-Key"}
	responseHeaders = []string{"Content-Type", "Retry-After", "Location"}
)

type Service struct {
	// Origin is empty where this deployment has no such service.
	Origin string
	// Prefix is the only part of the service readers may reach. Its process also
	// serves internal routes, such as chat's /trust/callback.
	Prefix string
	// Mount is where it is served here; the rest of the path is passed on.
	Mount    string
	Resolver httpapi.IdentityResolver
	Client   *http.Client
}

func Client() *http.Client { return &http.Client{Timeout: waitLimit} }

// StreamClient bounds only the wait for the first byte: a run streams for
// minutes.
func StreamClient() *http.Client {
	return &http.Client{Transport: &http.Transport{ResponseHeaderTimeout: waitLimit, DisableCompression: true}}
}

// Register serves everything below the mount path.
func (s Service) Register(mux httpapi.Mux) {
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		mux.HandleFunc(method+" "+s.Mount+"{path...}", s.Forward)
	}
	// Without a route of its own ServeMux redirects the bare path to the subtree.
	mux.HandleFunc(strings.TrimSuffix(s.Mount, "/"), func(w http.ResponseWriter, r *http.Request) {
		problem.Write(w, r, httpapi.NotFound())
	})
}

// Request is r addressed to the service under the caller's token. It has
// answered r already when it returns nil.
func (s Service) Request(w http.ResponseWriter, r *http.Request) *http.Request {
	refuse := func(p *problem.Problem) *http.Request {
		problem.Write(w, r, p)
		return nil
	}
	id, p := httpapi.RequireIdentity(w, r, s.Resolver)
	if p != nil {
		return refuse(p)
	}
	rest := strings.TrimPrefix(r.URL.EscapedPath(), s.Mount)
	if plain, err := url.PathUnescape(rest); err != nil || plain == "" ||
		strings.Contains(plain, "..") || strings.ContainsAny(plain, "?#\\") {
		return refuse(httpapi.NotFound())
	}
	if s.Origin == "" {
		return refuse(problem.Unavailable(errUnconfigured))
	}
	target := strings.TrimRight(s.Origin, "/") + s.Prefix + rest
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	out, err := http.NewRequestWithContext(r.Context(), r.Method, target, r.Body)
	if err != nil {
		return refuse(problem.Internal(err))
	}
	out.ContentLength = r.ContentLength
	out.Header.Set("Authorization", "Bearer "+id.AccessToken)
	out.Header.Set("Accept", "application/json")
	// Believed only from a private peer, which this relay is.
	out.Header.Set("CF-Connecting-IP", middleware.ClientIP(r))
	out.Header.Set(problem.HeaderRequestID, problem.RequestID(r.Context()))
	for _, name := range requestHeaders {
		if v := r.Header.Get(name); v != "" {
			out.Header.Set(name, v)
		}
	}
	return out
}

// Forward relays one exchange.
func (s Service) Forward(w http.ResponseWriter, r *http.Request) {
	req := s.Request(w, r)
	if req == nil {
		return
	}
	resp, err := s.Client.Do(req)
	if err != nil {
		problem.Write(w, r, problem.Unavailable(err))
		return
	}
	s.Answer(w, r, resp, responseLimit, nil)
}

// Answer passes resp on when it fits in limit. decorate may add headers once it
// is known that it does.
func (s Service) Answer(w http.ResponseWriter, r *http.Request, resp *http.Response, limit int64, decorate func(http.Header)) {
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		problem.Write(w, r, problem.Unavailable(err))
		return
	}
	if int64(len(body)) > limit {
		problem.Write(w, r, problem.Internal(errResponseLarge))
		return
	}
	for _, name := range responseHeaders {
		if v := resp.Header.Get(name); v != "" {
			w.Header().Set(name, v)
		}
	}
	if decorate != nil {
		decorate(w.Header())
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(body)
}
