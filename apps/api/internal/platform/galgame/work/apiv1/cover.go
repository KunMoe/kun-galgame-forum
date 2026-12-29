package apiv1

import (
	"context"
	"log/slog"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/galgame/client"
	"kun-galgame-api/internal/platform/galgame/kernel"
	"kun-galgame-api/pkg/problem"
)

type workCoverInput struct {
	WorkID  string `path:"work_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Work id."`
	CoverID string `path:"cover_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Catalog cover row id."`
}

type workCoverOutput struct {
	Body WorkCover
}

type workCoverEngagementOutput struct {
	Body WorkCoverEngagement
}

func (s *Service) getWorkCover(ctx context.Context, in *workCoverInput) (*workCoverOutput, error) {
	workID, coverID, d, p := s.coverOnWork(ctx, in.WorkID, in.CoverID)
	if p != nil {
		return nil, p
	}
	covers := coversOf(d, s.Cdn, s.coverTallies(ctx, workID), true)
	for _, c := range covers {
		id, ok := repr.ParseID(c.ID)
		if ok && id == coverID {
			return &workCoverOutput{Body: c}, nil
		}
	}
	return nil, httpapi.NotFound()
}

func (s *Service) putWorkCoverVote(ctx context.Context, in *workCoverInput) (*workCoverEngagementOutput, error) {
	return s.castCoverVote(ctx, in, true)
}

func (s *Service) deleteWorkCoverVote(ctx context.Context, in *workCoverInput) (*workCoverEngagementOutput, error) {
	return s.castCoverVote(ctx, in, false)
}

func (s *Service) castCoverVote(ctx context.Context, in *workCoverInput, vote bool) (*workCoverEngagementOutput, error) {
	user, p := s.RequireActive(ctx)
	if p != nil {
		return nil, p
	}
	token, p := httpapi.RequireToken(ctx)
	if p != nil {
		return nil, p
	}
	workID, coverID, _, p := s.coverOnWork(ctx, in.WorkID, in.CoverID)
	if p != nil {
		return nil, p
	}
	if s.catalog == nil {
		return nil, problem.Unavailable(kernel.ErrUnconfigured)
	}
	var err error
	if vote {
		_, err = s.catalog.VoteCover(ctx, token, int64(workID), int64(coverID))
	} else {
		_, err = s.catalog.UnvoteCover(ctx, token, int64(workID), int64(coverID))
	}
	if err != nil {
		return nil, kernel.UpstreamProblem(err, false)
	}
	s.dropCoverVoteCaches(ctx, user.ID, token, workID)
	tallies, err := s.catalog.WorkCoverVotes(ctx, int64(workID))
	if err != nil {
		slog.Warn("work cover vote: public tallies unavailable after write",
			"work_id", workID, "cover_id", coverID, "upstream_status", kernel.UpstreamStatus(err), "err", err)
		return nil, problem.Unavailable(err)
	}
	count := 0
	hasVoted := false
	for _, t := range tallies {
		if int(t.ID) == coverID {
			count = max(t.VoteCount, 0)
			hasVoted = t.Voted
			break
		}
	}
	if vote {
		hasVoted = true
	}
	return &workCoverEngagementOutput{Body: WorkCoverEngagement{
		Object: "work_cover_engagement", WorkID: repr.ID(workID), CoverID: repr.ID(coverID),
		VoteCount: count, Viewer: &WorkCoverEngagementViewer{HasVoted: hasVoted},
	}}, nil
}

func (s *Service) coverOnWork(ctx context.Context, rawWork, rawCover string) (int, int, *client.CatalogWorkDetail, *problem.Problem) {
	workID, ok := kernel.ParseWorkID(rawWork)
	if !ok {
		return 0, 0, nil, httpapi.NotFound()
	}
	coverID, ok := kernel.ParseWorkID(rawCover)
	if !ok {
		return 0, 0, nil, httpapi.NotFound()
	}
	detail := s.DetailCatalog()
	if detail == nil {
		return 0, 0, nil, problem.Internal(kernel.ErrUnconfigured)
	}
	d, found, absence, appErr := detail.CatalogWorkDetail(ctx, workID)
	if appErr != nil {
		return 0, 0, nil, kernel.CatalogUnavailable(appErr)
	}
	if !found || d == nil {
		return 0, 0, nil, kernel.AbsentWork(absence)
	}
	for _, c := range d.Covers {
		if int(c.ID) == coverID {
			return workID, coverID, d, nil
		}
	}
	return 0, 0, nil, httpapi.NotFound()
}
