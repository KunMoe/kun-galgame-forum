package middleware

import (
	"net/http"
	"slices"
	"strings"
)

const (
	corsMethods = "GET, POST, PUT, DELETE, PATCH, OPTIONS"
	corsHeaders = "Origin, Content-Type, Accept, Authorization, Idempotency-Key, If-Match, X-Request-ID, Last-Event-ID"
	corsExpose  = "X-Request-ID, Idempotency-Replayed, Location, ETag, Retry-After, Deprecation, Sunset, Link"
)

// CORS answers preflights from the allowed origins and lets every other request
// through.
func CORS(allowOrigins string) func(http.Handler) http.Handler {
	var allowed []string
	for origin := range strings.SplitSeq(allowOrigins, ",") {
		if origin = strings.ToLower(strings.TrimSpace(origin)); origin != "" {
			allowed = append(allowed, origin)
		}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Add("Vary", "Origin")
			origin := r.Header.Get("Origin")
			ok := origin != "" && slices.Contains(allowed, strings.ToLower(origin))
			if ok {
				h.Set("Access-Control-Allow-Origin", origin)
				h.Set("Access-Control-Allow-Credentials", "true")
			}
			if r.Method != http.MethodOptions || r.Header.Get("Access-Control-Request-Method") == "" {
				if ok {
					h.Set("Access-Control-Expose-Headers", corsExpose)
				}
				next.ServeHTTP(w, r)
				return
			}
			h.Add("Vary", "Access-Control-Request-Method")
			h.Add("Vary", "Access-Control-Request-Headers")
			if ok {
				h.Set("Access-Control-Allow-Methods", corsMethods)
				h.Set("Access-Control-Allow-Headers", corsHeaders)
				h.Set("Access-Control-Max-Age", "86400")
			}
			w.WriteHeader(http.StatusNoContent)
		})
	}
}
