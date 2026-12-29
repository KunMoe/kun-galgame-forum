// Package response writes the envelope of the few routes outside /api/v1.
package response

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"kun-galgame-api/pkg/errors"
)

func write(w http.ResponseWriter, status int, body map[string]any) {
	raw, err := json.Marshal(body)
	if err != nil {
		slog.Error("response: encode", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(raw)
}

func OK(w http.ResponseWriter, data any) {
	write(w, http.StatusOK, map[string]any{"code": errors.CodeOK, "message": "成功", "data": data})
}

func OKMessage(w http.ResponseWriter, msg string) {
	write(w, http.StatusOK, map[string]any{"code": errors.CodeOK, "message": msg})
}

func Error(w http.ResponseWriter, err *errors.AppError) {
	body := map[string]any{"code": err.Code, "message": err.Message}
	if len(err.Errors) > 0 {
		body["errors"] = err.Errors
	}
	write(w, err.StatusCode, body)
}
