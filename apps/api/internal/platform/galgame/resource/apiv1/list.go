package apiv1

import (
	"context"
	"maps"
	"slices"
	"strings"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/galgame/model"
	resourceRepo "kun-galgame-api/internal/platform/galgame/resource/repository"
	"kun-galgame-api/internal/platform/galgame/resourcerepr"
	"kun-galgame-api/pkg/problem"
)

func (s *Service) listGalgameResources(ctx context.Context, in *listGalgameResourcesInput) (*listGalgameResourcesOutput, error) {
	if p := s.ready(); p != nil {
		return nil, p
	}
	pg := pageOf(in.Page, in.Limit)
	if p := pg.CheckDepth(); p != nil {
		return nil, p
	}
	filter := resourceRepo.ListFilter{
		Q: in.Q, IncludeNSFW: in.IncludeNSFW, State: in.State,
	}
	sort := in.Sort
	if q := strings.TrimSpace(in.Q); q != "" {
		ids, p := s.searchWorkIDs(ctx, q, in.IncludeNSFW)
		if p != nil {
			return nil, p
		}
		filter.Q = q
		filter.CatalogWorkIDs = ids
		if len(ids) > 0 && (sort == "" || sort == "created_desc") {
			sort = "relevance"
		}
	} else {
		filter.Q = ""
	}
	authorIDs, n, p := s.countByAuthor(ctx, filter)
	if p != nil {
		return nil, p
	}
	filter.AuthorIDs = authorIDs
	rows, err := s.store.List(ctx, filter, sort, pg.Offset(), pg.Limit)
	if err != nil {
		return nil, problem.Internal(err)
	}
	items, p := s.assemble(ctx, rows, httpapi.User(ctx))
	if p != nil {
		return nil, p
	}
	return &listGalgameResourcesOutput{Body: repr.NewPageList(items, n, "eq")}, nil
}

func (s *Service) listWorkResources(ctx context.Context, in *listWorkResourcesInput) (*listGalgameResourcesOutput, error) {
	if p := s.ready(); p != nil {
		return nil, p
	}
	workID, ok := parseID(in.WorkID)
	if !ok {
		return nil, notFound()
	}
	if _, p := s.lookupWork(ctx, workID, includeRefs); p != nil {
		return nil, p
	}
	visible, err := s.works.WorkVisible(ctx, workID)
	if err != nil {
		return nil, problem.Internal(err)
	}
	if !visible {
		hidden, err := s.works.WorkHidden(ctx, workID)
		if err != nil {
			return nil, problem.Internal(err)
		}
		if hidden {
			return nil, notFound()
		}
		return &listGalgameResourcesOutput{Body: repr.NewPageList([]resourcerepr.GalgameResource{}, 0, "eq")}, nil
	}
	pg := pageOf(in.Page, in.Limit)
	if p := pg.CheckDepth(); p != nil {
		return nil, p
	}
	filter := resourceRepo.ListFilter{
		WorkID: workID, State: in.State, SkipNSFW: true,
	}
	authorIDs, n, p := s.countByAuthor(ctx, filter)
	if p != nil {
		return nil, p
	}
	filter.AuthorIDs = authorIDs
	rows, err := s.store.List(ctx, filter, "work", pg.Offset(), pg.Limit)
	if err != nil {
		return nil, problem.Internal(err)
	}
	items, p := s.assemble(ctx, rows, httpapi.User(ctx))
	if p != nil {
		return nil, p
	}
	return &listGalgameResourcesOutput{Body: repr.NewPageList(items, n, "eq")}, nil
}

func (s *Service) ListForUser(ctx context.Context, of model.UserResources, page, limit int) (repr.PageList[resourcerepr.GalgameResource], *problem.Problem) {
	var none repr.PageList[resourcerepr.GalgameResource]
	if p := s.ready(); p != nil {
		return none, p
	}
	pg := pageOf(page, limit)
	if p := pg.CheckDepth(); p != nil {
		return none, p
	}
	filter := resourceRepo.ListFilter{IncludeNSFW: of.IncludeNSFW, State: of.State}
	if of.Relation == "liked" {
		filter.LikedBy = of.UserID
	} else {
		filter.UploaderID = of.UserID
	}
	authorIDs, n, p := s.countByAuthor(ctx, filter)
	if p != nil {
		return none, p
	}
	filter.AuthorIDs = authorIDs
	rows, err := s.store.List(ctx, filter, "created_desc", pg.Offset(), pg.Limit)
	if err != nil {
		return none, problem.Internal(err)
	}
	items, p := s.assemble(ctx, rows, httpapi.User(ctx))
	if p != nil {
		return none, p
	}
	return repr.NewPageList(items, n, "eq"), nil
}

// countByAuthor returns the authors whose resources may be shown, and how many
// resources of the filter are theirs.
func (s *Service) countByAuthor(ctx context.Context, filter resourceRepo.ListFilter) ([]int, int, *problem.Problem) {
	counts, err := s.store.AuthorCounts(ctx, filter)
	if err != nil {
		return nil, 0, problem.Internal(err)
	}
	keep, p := s.keepAuthors(ctx, slices.Sorted(maps.Keys(counts)))
	if p != nil {
		return nil, 0, p
	}
	total := 0
	for _, id := range keep {
		total += counts[id]
	}
	return keep, total, nil
}
