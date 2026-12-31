package apiv1

import (
	"context"
	"strconv"
	"unicode/utf8"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/galgame/model"
	ratingRepo "kun-galgame-api/internal/platform/galgame/rating/repository"
	"kun-galgame-api/internal/platform/moemoepoint"
	"kun-galgame-api/pkg/problem"
)

type engagementOutput struct {
	Body RatingEngagement
}

func (s *Service) likeRating(ctx context.Context, in *ratingPathInput) (*engagementOutput, error) {
	return s.setLike(ctx, in.RatingID, true)
}

func (s *Service) unlikeRating(ctx context.Context, in *ratingPathInput) (*engagementOutput, error) {
	return s.setLike(ctx, in.RatingID, false)
}

func (s *Service) setLike(ctx context.Context, rawID string, want bool) (*engagementOutput, error) {
	if !s.ready() {
		return nil, problem.Internal(errUnconfigured)
	}
	viewer := httpapi.User(ctx)
	if p := s.requireActive(ctx, viewer); p != nil {
		return nil, p
	}
	r, p := s.owned(ctx, rawID)
	if p != nil {
		return nil, p
	}
	if p := s.readable(ctx, r); p != nil {
		return nil, p
	}
	if r.UserID == viewer.ID {
		return nil, problem.New(problem.CodeSelfLikeForbidden, "Users cannot like their own ratings.")
	}
	likeID := 0
	err := s.Store.InTx(ctx, func(tx *ratingRepo.Tx) error {
		var err error
		likeID, err = tx.SetLike(ctx, r.ID, viewer.ID, want)
		if err != nil || likeID == 0 || !want || s.Notify == nil {
			return err
		}
		preview := model.SummaryExcerpt(r.ShortSummaryText)
		if utf8.RuneCountInString(preview) > moemoepoint.TextPreviewLength {
			preview = string([]rune(preview)[:moemoepoint.TextPreviewLength])
		}
		return s.Notify(ctx, tx.Conn(), viewer.ID, r.UserID, preview, r.WorkID, r.ID)
	})
	if err != nil {
		return nil, problem.Internal(err)
	}
	if likeID > 0 && s.Award != nil {
		delta, event := 1, "liked"
		if !want {
			delta, event = -1, "unliked"
		}
		s.Award(r.UserID, delta, moemoepoint.ReasonLiked, moemoepoint.Ref("galgame_rating", r.ID),
			moemoepoint.Key(event, "galgame_rating_like_"+strconv.Itoa(likeID)))
	}
	fresh, err := s.Store.Get(ctx, r.ID)
	if err != nil {
		return nil, problem.Internal(err)
	}
	return &engagementOutput{Body: RatingEngagement{
		Object:    "rating_engagement",
		RatingID:  repr.ID(r.ID),
		LikeCount: max(fresh.LikeCount, 0),
		Viewer:    RatingEngagementViewer{HasLiked: want},
	}}, nil
}
