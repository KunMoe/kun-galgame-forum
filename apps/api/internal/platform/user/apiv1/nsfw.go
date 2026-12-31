package apiv1

import (
	"context"
	"log/slog"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/middleware"
	"kun-galgame-api/pkg/oauthclient"
	"kun-galgame-api/pkg/problem"
)

type putNsfwDisplayInput struct {
	Body putNsfwDisplayBody
}

type putNsfwDisplayBody struct {
	NsfwDisplay string `json:"nsfw_display" enum:"hide,blur,show" maxLength:"4" doc:"How adult content is shown: hide, blur, or show."`
}

type putNsfwDisplayOutput struct {
	Body NsfwDisplay
}

func (s *Users) putNsfwDisplay(ctx context.Context, in *putNsfwDisplayInput) (*putNsfwDisplayOutput, error) {
	if prob := s.readyOAuth(); prob != nil {
		return nil, prob
	}
	user := httpapi.User(ctx)
	if user == nil {
		return nil, problem.New(problem.CodeInvalidCredential, "The credential is invalid, expired, or revoked.")
	}
	state, err := s.oauth.PutAuthMeNSFW(httpapi.AccessToken(ctx), in.Body.NsfwDisplay)
	if err != nil {
		if oauthCode(err) == oauthclient.CodePreferencesScopeMissing {
			return nil, problem.New(problem.CodeScopeRequired, "The credential is valid but lacks the scope this operation needs.")
		}
		return nil, unavailable(err)
	}
	if cookie := middleware.GetSession(ctx); cookie != "" && s.redis != nil && !user.ViaBearer() {
		if serr := middleware.SetSessionContentStance(ctx, s.redis, cookie, true, state.NSFWDisplay); serr != nil {
			slog.Warn("session content stance writeback failed", "err", serr)
		}
	}
	if s.accounts != nil {
		s.accounts.Invalidate(user.ID)
	}
	return &putNsfwDisplayOutput{Body: NsfwDisplay{
		Object:      "nsfw_display",
		NsfwDisplay: state.NSFWDisplay,
	}}, nil
}
