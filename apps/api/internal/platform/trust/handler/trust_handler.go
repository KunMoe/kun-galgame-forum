package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"kun-galgame-api/internal/platform/trust/enforce"
	"kun-galgame-api/pkg/errors"
	"kun-galgame-api/pkg/response"
	"kun-galgame-api/pkg/trustclient"
)

type TrustHandler struct {
	enforce        *enforce.Service
	callbackSecret string
}

func NewTrustHandler(enforceService *enforce.Service, callbackSecret string) *TrustHandler {
	return &TrustHandler{enforce: enforceService, callbackSecret: callbackSecret}
}

func (h *TrustHandler) Callback(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		response.Error(w, errors.ErrBadRequest("回调内容无效"))
		return
	}
	if !trustclient.VerifyCallbackSignature(
		h.callbackSecret,
		r.Header.Get("X-Trust-Timestamp"),
		r.Header.Get("X-Trust-Signature"),
		body,
		time.Now(),
	) {
		response.Error(w, errors.ErrUnauthorized("回调签名校验失败"))
		return
	}
	var cb enforce.TrustCallback
	if err := json.Unmarshal(body, &cb); err != nil {
		response.Error(w, errors.ErrBadRequest("回调内容无效"))
		return
	}
	if err := h.enforce.Apply(r.Context(), cb); err != nil {
		response.Error(w, errors.ErrInternal("处置执行失败"))
		return
	}
	response.OK(w, map[string]bool{"ok": true})
}
