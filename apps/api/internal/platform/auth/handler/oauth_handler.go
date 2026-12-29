package handler

import (
	"encoding/json"
	"net/http"

	"kun-galgame-api/internal/infrastructure/middleware"
	authService "kun-galgame-api/internal/platform/auth/service"
	communitytrust "kun-galgame-api/internal/platform/community/trust"
	"kun-galgame-api/pkg/errors"
	"kun-galgame-api/pkg/response"
)

type OAuthHandler struct {
	authService *authService.AuthService
	secure      bool
	booster     *communitytrust.Reporter
}

func NewOAuthHandler(authService *authService.AuthService, isProd bool, booster *communitytrust.Reporter) *OAuthHandler {
	return &OAuthHandler{authService: authService, secure: isProd, booster: booster}
}

func (h *OAuthHandler) Callback(w http.ResponseWriter, r *http.Request) {
	var req authService.OAuthCallbackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, errors.ErrBadRequest("请求格式错误"))
		return
	}
	if err := req.Validate(); err != nil {
		response.Error(w, err)
		return
	}
	session, appErr := h.authService.OAuthCallback(r.Context(), &req)
	if appErr != nil {
		response.Error(w, appErr)
		return
	}
	if h.booster != nil {
		h.booster.Boost(session.User.ID, session.User.Roles)
	}
	http.SetCookie(w, middleware.SessionCookie(session.Token, int(middleware.SessionTTL.Seconds()), h.secure))
	response.OK(w, session.User)
}

func (h *OAuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(middleware.SessionCookieName); err == nil && cookie.Value != "" {
		_ = h.authService.Logout(r.Context(), cookie.Value)
	}
	http.SetCookie(w, middleware.SessionCookie("", -1, h.secure))
	response.OKMessage(w, "已登出")
}
