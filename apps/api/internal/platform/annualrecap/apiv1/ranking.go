package apiv1

import (
	"context"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/collect"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/annualrecap"
	"kun-galgame-api/pkg/perm"
	"kun-galgame-api/pkg/problem"
	"kun-galgame-api/pkg/userclient"
)

type yearPageInput struct {
	Year int `path:"year" minimum:"1970" maximum:"9999" doc:"The calendar year."`
	collect.PageNumber
}

type rankingOutput struct {
	Body repr.PageList[AnnualRecapRankingEntry]
}

type publishedInput struct {
	collect.PageNumber
}

type publishedOutput struct {
	Body repr.PageList[AnnualRecapSummary]
}

type usageOutput struct {
	Body AdminAnnualRecapUsage
}

type feedbackOutput struct {
	Body repr.PageList[AdminAnnualRecapFeedback]
}

func (s *Service) published(ctx context.Context, in *publishedInput) (*publishedOutput, error) {
	if prob := s.ready(); prob != nil {
		return nil, prob
	}
	if prob := in.CheckDepth(); prob != nil {
		return nil, prob
	}
	rows, total, err := s.store.PublishedPage(ctx, in.Offset(), in.Limit)
	if err != nil {
		return nil, problem.Internal(err)
	}
	users, err := s.users.Users(ctx, userclient.CollectIDs(rows, func(r annualrecap.Published) int { return r.UserID }))
	if err != nil {
		return nil, problem.Unavailable(err)
	}
	items := make([]AnnualRecapSummary, 0, len(rows))
	for _, r := range rows {
		owner, ok := users[r.UserID]
		if !ok || !userclient.IsRenderable(owner) {
			continue
		}
		items = append(items, AnnualRecapSummary{
			Object: "annual_recap_summary", Year: r.Year, Owner: repr.NewUserRef(s.cdn, owner),
			Persona: Persona(r.Persona), UpdatedAt: repr.Timestamp(r.UpdatedAt),
		})
	}
	return &publishedOutput{Body: repr.NewPageList(items, total, "eq")}, nil
}

func (s *Service) ranking(ctx context.Context, in *yearPageInput) (*rankingOutput, error) {
	if prob := s.ready(); prob != nil {
		return nil, prob
	}
	if prob := in.CheckDepth(); prob != nil {
		return nil, prob
	}
	rows, total, err := s.store.Ranking(ctx, in.Year, in.Offset(), in.Limit)
	if err != nil {
		return nil, problem.Internal(err)
	}
	users, err := s.users.Users(ctx, userclient.CollectIDs(rows, func(r annualrecap.Ranked) int { return r.UserID }))
	if err != nil {
		return nil, problem.Unavailable(err)
	}
	items := make([]AnnualRecapRankingEntry, 0, len(rows))
	for _, r := range rows {
		owner, ok := users[r.UserID]
		if !ok || !userclient.IsRenderable(owner) {
			continue
		}
		items = append(items, AnnualRecapRankingEntry{
			Object: "annual_recap_ranking_entry", Ranking: r.Rank, Owner: repr.NewUserRef(s.cdn, owner),
			Persona: Persona(r.Persona), IndexScore: r.GalgameIndex,
		})
	}
	return &rankingOutput{Body: repr.NewPageList(items, total, "eq")}, nil
}

func (s *Service) requireAdmin(ctx context.Context) *problem.Problem {
	if prob := s.ready(); prob != nil {
		return prob
	}
	if !httpapi.User(ctx).Can(perm.AdminDashboard) {
		return problem.New(problem.CodePermissionRequired, "The caller lacks the admin.dashboard permission.")
	}
	return nil
}

func (s *Service) usage(ctx context.Context, in *yearInput) (*usageOutput, error) {
	if prob := s.requireAdmin(ctx); prob != nil {
		return nil, prob
	}
	u, err := s.store.Usage(ctx, in.Year)
	if err != nil {
		return nil, problem.Internal(err)
	}
	return &usageOutput{Body: AdminAnnualRecapUsage{
		Object: "admin_annual_recap_usage", RecapCount: u.RecipientCount, ViewedCount: u.ViewedCount, PublicCount: u.PublicCount,
		DrawnCount: u.DrawnCount, DrawnMoemoepoint: u.DrawnPoints, RecapFeedbackCount: u.FeedbackCount,
	}}, nil
}

func (s *Service) feedback(ctx context.Context, in *yearPageInput) (*feedbackOutput, error) {
	if prob := s.requireAdmin(ctx); prob != nil {
		return nil, prob
	}
	if prob := in.CheckDepth(); prob != nil {
		return nil, prob
	}
	rows, total, err := s.store.FeedbackPage(ctx, in.Year, in.Offset(), in.Limit)
	if err != nil {
		return nil, problem.Internal(err)
	}
	users := s.users.Hydrate(ctx, userclient.CollectIDs(rows, func(r annualrecap.Recap) int { return r.UserID }))
	items := make([]AdminAnnualRecapFeedback, 0, len(rows))
	for _, r := range rows {
		items = append(items, AdminAnnualRecapFeedback{
			Object: "admin_annual_recap_feedback", Owner: repr.NewUserRef(s.cdn, users[r.UserID]),
			RecapFeedback: r.Feedback, SentAt: repr.Timestamp(*r.FeedbackAt),
		})
	}
	return &feedbackOutput{Body: repr.NewPageList(items, total, "eq")}, nil
}
