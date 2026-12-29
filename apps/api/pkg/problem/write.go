package problem

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
)

// Write answers r with p. A caller that went away is not an error.
func Write(w http.ResponseWriter, r *http.Request, p *Problem) {
	if p == nil {
		p = New(CodeInternalError, internalDetail)
	}
	if p.Errors == nil {
		p.Errors = []FieldError{}
	}
	p.RequestID = RequestID(r.Context())
	p.Instance = Instance(*r.URL)
	LogCause(p)
	body, err := json.Marshal(p)
	if err != nil {
		slog.Error("problem: encode", "request_id", p.RequestID, "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set(HeaderRequestID, p.RequestID)
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Type", ContentType)
	if p.Status == http.StatusUnauthorized {
		h.Set("WWW-Authenticate", `Bearer realm="kungal"`)
	}
	w.WriteHeader(p.Status)
	_, _ = w.Write(body)
}

func Instance(u url.URL) string {
	path := u.EscapedPath()
	if u.RawQuery != "" {
		return path + "?" + u.RawQuery
	}
	return path
}
