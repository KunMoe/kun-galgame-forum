package apiv1

import (
	"context"
	"errors"
	"strings"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/annualrecap"
	"kun-galgame-api/pkg/problem"
)

type drawOutput struct {
	Body AnnualRecapDraw
}

type AnnualRecapFeedbackPut struct {
	RecapFeedback *string `json:"recap_feedback" maxLength:"2000" doc:"What to tell the site, as plain text, trimmed. null or blank takes it back. Free text; never use it as a decision input."`
}

type feedbackInput struct {
	Year int `path:"year" minimum:"1970" maximum:"9999" doc:"The calendar year."`
	Body AnnualRecapFeedbackPut
}

func (s *Service) markViewed(ctx context.Context, in *yearInput) (*recapOutput, error) {
	if prob := s.ready(); prob != nil {
		return nil, prob
	}
	if err := s.store.MarkViewed(ctx, httpapi.User(ctx).ID, in.Year); err != nil {
		return nil, problem.Internal(err)
	}
	return s.mine(ctx, in.Year)
}

func (s *Service) putFeedback(ctx context.Context, in *feedbackInput) (*recapOutput, error) {
	if prob := s.ready(); prob != nil {
		return nil, prob
	}
	text := ""
	if in.Body.RecapFeedback != nil {
		text = strings.TrimSpace(*in.Body.RecapFeedback)
	}
	if err := s.store.SetFeedback(ctx, httpapi.User(ctx).ID, in.Year, text); err != nil {
		return nil, problem.Internal(err)
	}
	return s.mine(ctx, in.Year)
}

func (s *Service) draw(ctx context.Context, in *yearInput) (*drawOutput, error) {
	if prob := s.ready(); prob != nil {
		return nil, prob
	}
	row, err := s.store.Draw(ctx, httpapi.User(ctx).ID, in.Year, s.award)
	switch {
	case errors.Is(err, annualrecap.ErrAlreadyDrawn):
		return nil, problem.New(problem.CodeAlreadyExists, "The caller has already drawn this year.")
	case errors.Is(err, annualrecap.ErrGrantFailed):
		return nil, problem.Unavailable(err)
	case err != nil:
		return nil, problem.Internal(err)
	case row == nil:
		return nil, notFound()
	}
	return &drawOutput{Body: *drawOf(row)}, nil
}

func drawOf(row *annualrecap.Recap) *AnnualRecapDraw {
	if row.DrawnAt == nil || row.DrawPoints == nil {
		return nil
	}
	return &AnnualRecapDraw{MoemoepointAwarded: *row.DrawPoints, CreditedAt: repr.Timestamp(*row.DrawnAt)}
}
