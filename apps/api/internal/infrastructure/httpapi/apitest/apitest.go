// Package apitest asks a handler one request without a network.
package apitest

import (
	"net/http"
	"net/http/httptest"

	"kun-galgame-api/internal/infrastructure/httpapi"

	"github.com/danielgtaylor/huma/v2"
)

func Do(h http.Handler, req *http.Request) *http.Response {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Result()
}

// New serves the v1 operations of registrars alone.
func New(deps httpapi.Deps, registrars ...func(huma.API)) (http.Handler, huma.API) {
	mux := http.NewServeMux()
	api := httpapi.Setup(mux, deps, registrars...)
	return httpapi.Serve(mux), api
}
