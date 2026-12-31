package apiv1

import (
	"context"
	"slices"
	"sort"
	"strings"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/galgame/kernel"
	workapiv1 "kun-galgame-api/internal/platform/galgame/work/apiv1"
	"kun-galgame-api/internal/platform/galgame/workrepr"
	"kun-galgame-api/pkg/problem"
)

type listCollectionWorksInput struct {
	CollectionID string `path:"collection_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Catalog folder id."`
	Page         int    `query:"page" minimum:"1" default:"1" doc:"1-based page number. page × limit may not exceed 10000."`
	Limit        int    `query:"limit" minimum:"1" maximum:"100" default:"24" doc:"Page size. 1–100, default 24. Values above 100 are rejected, not clamped."`
	IncludeNSFW  bool   `query:"include_nsfw" default:"false" doc:"When true, adult works are included. Default false."`
	Sort         string `query:"sort" enum:"favorited_desc,favorited_asc,released_desc,released_asc" default:"favorited_desc" maxLength:"14" doc:"favorited: when the work was put in this collection. released: the work's release date; works without one come last either way. Ties break on favorited_desc."`
}

type collectionWorkInput struct {
	CollectionID string `path:"collection_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Catalog folder id."`
	WorkID       string `path:"work_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Work id."`
	IncludeNSFW  bool   `query:"include_nsfw" default:"false" doc:"When true, an adult work is returned. Default false: an adult work in the collection is NOT_FOUND."`
}

type collectionWorkOutput struct {
	Body workrepr.WorkSummary
}

type collectionWorkEngagementOutput struct {
	Body CollectionWorkEngagement
}

func (s *Service) listCollectionWorks(ctx context.Context, in *listCollectionWorksInput) (*workapiv1.WorkSummaryPageOutput, error) {
	folder, token, _, err := s.visibleFolder(ctx, in.CollectionID)
	if err != nil {
		return nil, err
	}
	pg := kernel.BrowsePage(in.Page, in.Limit)
	if prob := pg.CheckDepth(); prob != nil {
		return nil, prob
	}
	if s.Hydrator == nil {
		return nil, problem.Internal(kernel.ErrUnconfigured)
	}
	items, iErr := s.loadFolderItems(ctx, folder, token)
	if iErr != nil {
		return nil, kernel.UpstreamProblem(iErr, token != "")
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].CreatedAt != items[j].CreatedAt {
			return items[i].CreatedAt > items[j].CreatedAt
		}
		return items[i].WorkID > items[j].WorkID
	})
	population, p := s.folderPopulation(ctx, folder, items, in.IncludeNSFW)
	if p != nil {
		return nil, p
	}
	ordered := sortFolderMembers(population, in.Sort)
	n, rel := len(ordered), "eq"
	start := pg.Offset()
	pageIDs := []int{}
	if start < len(ordered) {
		end := min(start+pg.Limit, len(ordered))
		for _, m := range ordered[start:end] {
			pageIDs = append(pageIDs, m.WorkID)
		}
	}
	summaries, p := s.Hydrator.ByIDs(ctx, pageIDs, in.IncludeNSFW)
	if p != nil {
		return nil, p
	}
	return &workapiv1.WorkSummaryPageOutput{Body: repr.NewPageList(summaries, n, rel)}, nil
}

// members arrive newest favorite first, the order the population is built in.
func sortFolderMembers(members []folderMember, sortBy string) []folderMember {
	out := slices.Clone(members)
	switch sortBy {
	case "favorited_asc":
		slices.Reverse(out)
	case "released_desc", "released_asc":
		desc := sortBy == "released_desc"
		slices.SortStableFunc(out, func(a, b folderMember) int {
			switch {
			case a.Released == b.Released:
				return 0
			case a.Released == "":
				return 1
			case b.Released == "":
				return -1
			case desc:
				return strings.Compare(b.Released, a.Released)
			default:
				return strings.Compare(a.Released, b.Released)
			}
		})
	}
	return out
}

func (s *Service) getCollectionWork(ctx context.Context, in *collectionWorkInput) (*collectionWorkOutput, error) {
	folder, token, _, err := s.visibleFolder(ctx, in.CollectionID)
	if err != nil {
		return nil, err
	}
	workID, ok := kernel.ParseWorkID(in.WorkID)
	if !ok {
		return nil, httpapi.NotFound()
	}
	items, iErr := s.loadFolderItems(ctx, folder, token)
	if iErr != nil {
		return nil, kernel.UpstreamProblem(iErr, token != "")
	}
	found := false
	for _, it := range items {
		if int(it.WorkID) == workID {
			found = true
			break
		}
	}
	if !found {
		return nil, httpapi.NotFound()
	}
	if s.Hydrator == nil {
		return nil, problem.Internal(kernel.ErrUnconfigured)
	}
	sums, p := s.Hydrator.ByIDs(ctx, []int{workID}, in.IncludeNSFW)
	if p != nil {
		return nil, p
	}
	if len(sums) != 1 {
		return nil, httpapi.NotFound()
	}
	if !in.IncludeNSFW && sums[0].IsNSFW {
		return nil, httpapi.NotFound()
	}
	return &collectionWorkOutput{Body: sums[0]}, nil
}

func (s *Service) putCollectionWork(ctx context.Context, in *collectionWorkInput) (*collectionWorkEngagementOutput, error) {
	user, p := s.RequireActive(ctx)
	if p != nil {
		return nil, p
	}
	token, p := httpapi.RequireToken(ctx)
	if p != nil {
		return nil, p
	}
	folderID, ok := parseCollectionID(in.CollectionID)
	if !ok {
		return nil, httpapi.NotFound()
	}
	workID, ok := kernel.ParseWorkID(in.WorkID)
	if !ok {
		return nil, httpapi.NotFound()
	}
	work, p := s.CatalogWork(ctx, workID)
	if p != nil {
		return nil, p
	}
	if s.catalog == nil {
		return nil, problem.Unavailable(kernel.ErrUnconfigured)
	}
	holding, err := s.foldersHolding(ctx, token, workID)
	if err != nil {
		return nil, kernel.UpstreamProblem(err, true)
	}
	firstAdd := len(holding) == 0
	if err := s.catalog.PutFolderItem(ctx, token, folderID, int64(workID)); err != nil {
		return nil, kernel.UpstreamProblem(err, true)
	}
	if firstAdd {
		s.firstAddSideEffects(ctx, user.ID, workID)
	}
	if !holding[folderID] {
		s.feedCollectionWorkAdded(ctx, folderID, user.ID, workID, work)
	}
	return &collectionWorkEngagementOutput{Body: CollectionWorkEngagement{
		Object: "collection_work_engagement", CollectionID: repr.ID(int(folderID)), WorkID: repr.ID(workID),
		Viewer: &CollectionWorkEngagementViewer{HasWork: true},
	}}, nil
}

func (s *Service) deleteCollectionWork(ctx context.Context, in *collectionWorkInput) (*collectionWorkEngagementOutput, error) {
	user, p := s.RequireActive(ctx)
	if p != nil {
		return nil, p
	}
	token, p := httpapi.RequireToken(ctx)
	if p != nil {
		return nil, p
	}
	folderID, ok := parseCollectionID(in.CollectionID)
	if !ok {
		return nil, httpapi.NotFound()
	}
	workID, ok := kernel.ParseWorkID(in.WorkID)
	if !ok {
		return nil, httpapi.NotFound()
	}
	if _, p := s.CatalogWork(ctx, workID); p != nil {
		return nil, p
	}
	if s.catalog == nil {
		return nil, problem.Unavailable(kernel.ErrUnconfigured)
	}
	holding, err := s.foldersHolding(ctx, token, workID)
	if err != nil {
		return nil, kernel.UpstreamProblem(err, true)
	}
	lastRemove := holding[folderID] && len(holding) == 1
	// Catalog answers 204 for a membership that is not there and 404 only for a
	// folder that is not the caller's. With no precheck in front, swallowing
	// that 404 would turn someone else's folder into 200 has_work:false.
	if err := s.catalog.DeleteFolderItem(ctx, token, folderID, int64(workID)); err != nil {
		return nil, kernel.UpstreamProblem(err, true)
	}
	if lastRemove {
		s.lastRemoveSideEffects(ctx, user.ID, workID)
	}
	return &collectionWorkEngagementOutput{Body: CollectionWorkEngagement{
		Object: "collection_work_engagement", CollectionID: repr.ID(int(folderID)), WorkID: repr.ID(workID),
		Viewer: &CollectionWorkEngagementViewer{HasWork: false},
	}}, nil
}

// There is no MyFolder precheck before the item writes: catalog's own write
// checks the folder is the caller's (ownedFolder → 404, infra user_folder.go).
func (s *Service) foldersHolding(ctx context.Context, token string, workID int) (map[int64]bool, error) {
	holdings, err := s.catalog.MyFolderHoldings(ctx, token, []int64{int64(workID)})
	if err != nil {
		return nil, err
	}
	out := map[int64]bool{}
	for _, h := range holdings {
		if h.WorkID != int64(workID) {
			continue
		}
		for _, id := range h.FolderIDs {
			out[id] = true
		}
	}
	return out, nil
}
