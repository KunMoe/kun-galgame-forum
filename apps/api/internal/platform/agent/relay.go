// Package agent serves the NextMoe assistant under /api/v1/agent. The assistant
// finds the site from the token's client_id, so the forum stores nothing of a
// conversation.
package agent

import (
	"context"
	"io"
	"net/http"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/relay"
	"kun-galgame-api/pkg/problem"
)

const (
	mountPath   = httpapi.Prefix + "/agent/"
	uploadLimit = 16 << 20
)

type Relay struct {
	service relay.Service
	stream  *http.Client

	closing context.Context
	close   context.CancelFunc
}

func NewRelay(origin string, resolver httpapi.IdentityResolver) *Relay {
	closing, stop := context.WithCancel(context.Background())
	return &Relay{
		service: relay.Service{
			Origin: origin, Prefix: "/v2/agent/", Mount: mountPath, Resolver: resolver, Client: relay.Client(),
		},
		stream:  relay.StreamClient(),
		closing: closing, close: stop,
	}
}

// Close ends every open stream. The page picks its run back up through
// Last-Event-ID.
func (r *Relay) Close() { r.close() }

func (r *Relay) Mount(mux httpapi.Mux) {
	mux.HandleFunc("GET "+mountPath+"runs/{id}/stream", r.Stream)
	mux.HandleFunc("GET "+mountPath+"uploads/{id}", r.Upload)
	r.service.Register(mux)
}

// Upload is the user's own bytes served from the site's origin, so it is
// sandboxed: an image type the agent's settings later allow (svg) must not run
// script here.
func (r *Relay) Upload(w http.ResponseWriter, in *http.Request) {
	req := r.service.Request(w, in)
	if req == nil {
		return
	}
	resp, err := r.service.Client.Do(req)
	if err != nil {
		problem.Write(w, in, problem.Unavailable(err))
		return
	}
	r.service.Answer(w, in, resp, uploadLimit, func(h http.Header) {
		if resp.StatusCode >= http.StatusMultipleChoices {
			return
		}
		if v := resp.Header.Get("Cache-Control"); v != "" {
			h.Set("Cache-Control", v)
		}
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "sandbox; default-src 'none'; img-src 'self'")
	})
}

// Stream ends when the reader leaves, the run finishes or the server stops; a
// dropped one is picked back up through Last-Event-ID.
func (r *Relay) Stream(w http.ResponseWriter, in *http.Request) {
	ctx, cancel := context.WithCancel(in.Context())
	defer cancel()
	defer context.AfterFunc(r.closing, cancel)()

	req := r.service.Request(w, in.WithContext(ctx))
	if req == nil {
		return
	}
	req.Header.Set("Accept", "text/event-stream")
	if last := in.Header.Get("Last-Event-ID"); last != "" {
		req.Header.Set("Last-Event-ID", last)
	}
	resp, err := r.stream.Do(req)
	if err != nil {
		problem.Write(w, in, problem.Unavailable(err))
		return
	}
	if resp.StatusCode != http.StatusOK {
		r.service.Answer(w, in, resp, uploadLimit, nil)
		return
	}
	defer func() { _ = resp.Body.Close() }()

	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache, no-transform")
	h.Set("X-Accel-Buffering", "no")
	if v := resp.Header.Get("X-Vercel-Ai-Ui-Message-Stream"); v != "" {
		h.Set("X-Vercel-Ai-Ui-Message-Stream", v)
	}
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(flushing{w, http.NewResponseController(w)}, resp.Body)
}

// flushing sends every chunk on as it arrives.
type flushing struct {
	w  io.Writer
	rc *http.ResponseController
}

func (f flushing) Write(b []byte) (int, error) {
	n, err := f.w.Write(b)
	if err != nil {
		return n, err
	}
	return n, f.rc.Flush()
}
