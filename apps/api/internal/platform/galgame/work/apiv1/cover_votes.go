package apiv1

import (
	"context"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/galgame/kernel"
	readerapiv1 "kun-galgame-api/internal/platform/galgame/reader/apiv1"
	"kun-galgame-api/pkg/problem"
)

type listMyCoverVotesOutput struct {
	Body repr.BatchList[MyCoverVote]
}

func (s *Service) listMyCoverVotes(ctx context.Context, in *readerapiv1.MyWorkIDsInput) (*listMyCoverVotesOutput, error) {
	user, p := s.RequireActive(ctx)
	if p != nil {
		return nil, p
	}
	token, p := httpapi.RequireToken(ctx)
	if p != nil {
		return nil, p
	}
	if s.Works == nil || s.catalog == nil {
		return nil, problem.Internal(kernel.ErrUnconfigured)
	}
	ids, missing, p := s.ReadableRequest(ctx, in.WorkIDs)
	if p != nil {
		return nil, p
	}
	votes, err := s.myCoverVotes(ctx, user.ID, token)
	if err != nil {
		return nil, kernel.UpstreamProblem(err, true)
	}
	voted := map[int64]int64{}
	for _, v := range votes {
		voted[v.WorkID] = v.CoverID
	}
	items := make([]MyCoverVote, 0, len(ids))
	for _, id := range ids {
		item := MyCoverVote{Object: "my_cover_vote", WorkID: repr.ID(id)}
		if cover, ok := voted[int64(id)]; ok {
			c := repr.ID(int(cover))
			item.VotedCoverID = &c
		}
		items = append(items, item)
	}
	return &listMyCoverVotesOutput{Body: repr.NewBatchList(items, missing)}, nil
}
