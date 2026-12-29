package apiv1

import (
	"context"
	"sync"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/infrastructure/middleware"
	"kun-galgame-api/internal/platform/galgame/client"
	entityapiv1 "kun-galgame-api/internal/platform/galgame/entity/apiv1"
	"kun-galgame-api/internal/platform/galgame/kernel"
	"kun-galgame-api/internal/platform/galgame/workrepr"
	"kun-galgame-api/pkg/catalogclient"
	"kun-galgame-api/pkg/perm"
	"kun-galgame-api/pkg/problem"
	"kun-galgame-api/pkg/userclient"
)

type getWorkInput struct {
	WorkID      string `path:"work_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Catalog work id, which is also the forum galgame page id."`
	IncludeNSFW bool   `query:"include_nsfw" default:"false" doc:"When true, adult tags are included and images are not gated. Default false: adult tags are stripped, and covers, screenshots and character art not graded safe are left out."`
}

type getWorkOutput struct {
	Body Work
}

func (s *Service) getWork(ctx context.Context, in *getWorkInput) (*getWorkOutput, error) {
	if s == nil || s.Works == nil {
		return nil, problem.Internal(kernel.ErrUnconfigured)
	}
	workID, ok := kernel.ParseWorkID(in.WorkID)
	if !ok {
		return nil, httpapi.NotFound()
	}
	detail := s.DetailCatalog()
	if detail == nil {
		return nil, problem.Internal(kernel.ErrUnconfigured)
	}
	d, found, absence, appErr := detail.CatalogWorkDetail(ctx, workID)
	if appErr != nil {
		return nil, kernel.CatalogUnavailable(appErr)
	}
	if !found {
		return nil, kernel.AbsentWork(absence)
	}
	if s.Store != nil && s.Store.Ready() {
		if err := s.Store.IncrementView(ctx, workID); err != nil {
			return nil, problem.Internal(err)
		}
	}
	body, p := s.assembleWork(ctx, workID, d, in.IncludeNSFW, httpapi.User(ctx))
	if p != nil {
		return nil, p
	}
	return &getWorkOutput{Body: body}, nil
}

func (s *Service) assembleWork(
	ctx context.Context,
	workID int,
	d *client.CatalogWorkDetail,
	includeNSFW bool,
	user *middleware.UserInfo,
) (Work, *problem.Problem) {
	var (
		lookups   sync.WaitGroup
		engines   []entityapiv1.Engine
		series    []entityapiv1.SeriesSummary
		companies []WorkCompany
		tallies   []catalogclient.CoverTally
	)
	lookups.Go(func() { engines = s.enginesOf(ctx, d) })
	lookups.Go(func() { series = s.seriesOf(ctx, d) })
	lookups.Go(func() { companies = s.companiesOf(ctx, d) })
	lookups.Go(func() { tallies = s.coverTallies(ctx, workID) })
	related := relatedWorksOf(ctx, d, s.Cdn)
	lookups.Go(func() { s.fillRelatedMakers(ctx, related) })
	defer lookups.Wait()

	item := d.ListItem()
	summary := workrepr.WorkSummary{
		WorkRef:           workrepr.Ref(ctx, &item, s.Cdn),
		Banner:            workrepr.Banner(&item, s.Cdn),
		Maker:             workrepr.Maker(&item),
		ResourcePlatforms: []workrepr.ResourcePlatform{},
		ResourceLanguages: []workrepr.ResourceLanguage{},
	}
	date, precision := workrepr.Release(item.ReleaseDate)
	summary.ReleaseDate, summary.ReleaseDatePrecision = date, precision
	if s.Hydrator != nil {
		hydrated, p := s.Hydrator.FromRows(ctx, []client.CatalogWorkListItem{item})
		if p != nil {
			return Work{}, p
		}
		if len(hydrated) == 1 {
			summary = hydrated[0]
		}
	}

	name := workrepr.Name(d.DisplayName, d.Latin, client.LocalizedValues(d.Localized))
	out := Work{
		WorkSummary:      summary,
		Aliases:          aliasesOf(d, name.DisplayName),
		OriginalLanguage: originalLanguageOf(d.OLang),
		ContentRating:    ContentRatingOf(d.ContentRating),
		Intros:           workrepr.Intros(d.IntroRows()),
		Links:            linksOf(d),
		ExternalRefs:     externalRefsOf(d),
		RelatedWorks:     related,
		Tags:             tagsOf(d, includeNSFW),
		Credits:          creditsOf(d),
		Roster:           charactersOf(ctx, d, s.Cdn, includeNSFW),
		ResourceTypes:    []workrepr.ResourceType{},
		FavoriteCount:    favoriteCountOf(d),
		Contributors:     []repr.UserRef{},
		ExternalRatings:  externalRatingsOf(d),
		Playtimes:        playtimesOf(d),
		CreatedAt:        catalogTime(d.Created),
		UpdatedAt:        catalogTime(d.Updated),

		IsResourceHostedElsewhere: !d.HostsResources(),
	}
	if score, count, ok := nextmoeRating(d); ok {
		out.RatingScore, out.RatingCount = &score, count
	}
	if s.storeLinks != nil {
		brief := client.CatalogItemToBrief(ctx, &item)
		out.Dlsite = workrepr.DlsiteOf(s.storeLinks.Resolve(workID, brief.DlsiteWorkno()))
	}

	var creatorID int
	if s.Store != nil && s.Store.Ready() {
		local, ok, err := s.Store.FindLocal(ctx, workID)
		if err != nil {
			return Work{}, problem.Internal(err)
		}
		if ok {
			out.ViewCount = max(local.View, 0)
			out.LikeCount = max(local.LikeCount, 0)
			out.IsPublished = local.Published
			out.IsResourcePublishBanned = local.ResourcePublishBanned
			if local.ResourcePublishBanned {
				out.ResourcePublishBanReason = local.ResourcePublishBanReason
			}
			if local.CreatorUserID != nil {
				creatorID = *local.CreatorUserID
			}
		}
		types, err := s.Store.ResourceTypes(ctx, workID)
		if err != nil {
			return Work{}, problem.Internal(err)
		}
		out.ResourceTypes = resourceTypesOf(types)
	}

	contribIDs := []int{}
	if s.Store != nil && s.Store.Ready() {
		ids, err := s.Store.ContributorIDs(ctx, workID, contributorMax)
		if err != nil {
			return Work{}, problem.Internal(err)
		}
		contribIDs = ids
	}
	userIDs := append([]int{}, contribIDs...)
	if creatorID > 0 {
		userIDs = append(userIDs, creatorID)
	}
	var users map[int]userclient.User
	if len(userIDs) > 0 {
		var p *problem.Problem
		users, p = s.LookupUsers(ctx, userIDs)
		if p != nil {
			return Work{}, p
		}
	}
	if creatorID > 0 && userclient.Renderable(users, creatorID) {
		ref := repr.NewUserRef(s.Cdn, users[creatorID])
		out.Creator = &ref
	}
	for _, id := range contribIDs {
		if !userclient.Renderable(users, id) {
			continue
		}
		out.Contributors = append(out.Contributors, repr.NewUserRef(s.Cdn, users[id]))
	}

	lookups.Wait()
	out.Engines, out.Series, out.Companies = engines, series, companies
	out.Covers = coversOf(d, s.Cdn, tallies, includeNSFW)
	out.Screenshots = screenshotsOf(d, s.Cdn, includeNSFW)

	if user != nil {
		viewer, p := s.workViewer(ctx, user, workID)
		if p != nil {
			return Work{}, p
		}
		out.Viewer = viewer
	}
	return out, nil
}

// Nothing here reads catalog with the reader's token. The detail GET runs in
// SSR for every tab a browser restores, and on 2026-09-24 one reader's
// restored tabs spent catalog's per-uid bucket (100 a minute across every app)
// at four calls each. The reader's own state is on GET /me/works.
func (s *Service) workViewer(ctx context.Context, user *middleware.UserInfo, workID int) (*WorkViewer, *problem.Problem) {
	v := &WorkViewer{CanBanResourcePublish: user.Can(perm.GalgameBanResourcePublish)}
	if s.Store != nil && s.Store.Ready() {
		liked, err := s.Store.HasLiked(ctx, user.ID, workID)
		if err != nil {
			return nil, problem.Internal(err)
		}
		v.HasLiked = liked
	}
	return v, nil
}
