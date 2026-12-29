package apiv1

import (
	"context"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/platform/galgame/kernel"
	"kun-galgame-api/pkg/catalogclient"
	"kun-galgame-api/pkg/problem"
)

type getUserPlaytimeTotalInput struct {
	UserID      string `path:"user_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"User id."`
	IncludeNSFW bool   `query:"include_nsfw" default:"false" doc:"When true, playtime on adult works counts toward minutes. Default false."`
}

type UserPlaytimeTotal struct {
	Object               string `json:"object" enum:"user_playtime_total" maxLength:"19" doc:"Type discriminant. Always user_playtime_total."`
	TotalPlaytimeMinutes *int64 `json:"total_playtime_minutes" minimum:"0" doc:"The user's playtime summed over every work they have one on, each work counted once at the most minutes any application reported. null when catalog does not report a total yet."`
}

type userPlaytimeTotalOutput struct {
	Body UserPlaytimeTotal
}

func (s *Service) getUserPlaytimeTotal(ctx context.Context, in *getUserPlaytimeTotalInput) (*userPlaytimeTotalOutput, error) {
	ownerID, ok := kernel.ParseWorkID(in.UserID)
	if !ok {
		return nil, httpapi.NotFound()
	}
	if s.Users == nil || s.catalog == nil {
		return nil, problem.Internal(kernel.ErrUnconfigured)
	}
	_, renderable, p := s.LookupOwner(ctx, int64(ownerID))
	if p != nil {
		return nil, p
	}
	user := kernel.CallerUser(ctx)
	isOwner := user != nil && user.ID == ownerID
	if !renderable && !isOwner {
		return nil, httpapi.NotFound()
	}
	token := ""
	if isOwner {
		if token, p = httpapi.RequireToken(ctx); p != nil {
			return nil, p
		}
	}
	page, err := s.catalog.WorkRecords(ctx, token, catalogclient.WorkRecordsQuery{
		UserID:        int64(ownerID),
		SFWOnly:       !in.IncludeNSFW,
		Limit:         1,
		Record:        "playtime",
		PlaytimeTotal: true,
	})
	if err != nil {
		return nil, mapWorkRecordsErr(err, isOwner)
	}
	return &userPlaytimeTotalOutput{Body: UserPlaytimeTotal{Object: "user_playtime_total", TotalPlaytimeMinutes: page.PlaytimeTotalMinutes}}, nil
}
