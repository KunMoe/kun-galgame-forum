package apiv1

import (
	"context"
	"errors"
	"log/slog"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/user/service"
	"kun-galgame-api/pkg/problem"
)

type getMeOutput struct {
	Body Me
}

func (s *Users) getMe(ctx context.Context, _ *struct{}) (*getMeOutput, error) {
	if prob := s.readyUsers(); prob != nil {
		return nil, prob
	}
	user := httpapi.User(ctx)
	if user == nil {
		return nil, problem.New(problem.CodeInvalidCredential, "The credential is invalid, expired, or revoked.")
	}
	st, err := s.users.Me(ctx, user.ID, !s.directMessagesMoved)
	if err != nil {
		if errors.Is(err, service.ErrUpstream) {
			return nil, unavailable(err)
		}
		return nil, problem.Internal(err)
	}
	var recapYear *int
	if s.unviewedRecap != nil {
		if recapYear, err = s.unviewedRecap(ctx, user.ID); err != nil {
			slog.Warn("me: unviewed annual recap not read", "user_id", user.ID, "err", err)
		}
	}
	return &getMeOutput{Body: Me{
		Object:                  "me",
		ID:                      repr.ID(user.ID),
		Moemoepoint:             st.Moemoepoint,
		HasCheckedInToday:       st.HasCheckedInToday,
		HasUnreadMessages:       st.HasUnreadMessages,
		IsCreator:               st.IsCreator,
		ToolsetUploadTodayBytes: st.ToolsetUploadTodayBytes,
		UnviewedAnnualRecapYear: recapYear,
	}}, nil
}
