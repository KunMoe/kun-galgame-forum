package app

import (
	"context"

	"kun-galgame-api/internal/platform/galgame"
	"kun-galgame-api/internal/platform/galgame/catalogsync"
	mergeapiv1 "kun-galgame-api/internal/platform/galgame/merge/apiv1"
	mergeRepo "kun-galgame-api/internal/platform/galgame/merge/repository"
	mergeService "kun-galgame-api/internal/platform/galgame/merge/service"
	"kun-galgame-api/internal/platform/galgame/rating"
	ratingapiv1 "kun-galgame-api/internal/platform/galgame/rating/apiv1"
	ratingRepo "kun-galgame-api/internal/platform/galgame/rating/repository"
	ratingService "kun-galgame-api/internal/platform/galgame/rating/service"
	galgameRepo "kun-galgame-api/internal/platform/galgame/repository"
	resourceapiv1 "kun-galgame-api/internal/platform/galgame/resource/apiv1"
	resourceRepo "kun-galgame-api/internal/platform/galgame/resource/repository"
	"kun-galgame-api/internal/platform/galgame/workrepr"
	quizapiv1 "kun-galgame-api/internal/platform/quiz/apiv1"
	quizRepo "kun-galgame-api/internal/platform/quiz/repository"
	"kun-galgame-api/pkg/catalogclient"
	"kun-galgame-api/pkg/errors"
)

func (a *App) newGalgames(c *clients) *galgame.Module {
	return galgame.New(galgame.Deps{
		Works: c.works, Votes: c.catalog, Folders: c.catalog, Reader: c.catalog, Claims: c.catalog,
		Users: c.users, Check: a.TrustCheck, Scan: a.TrustScan, StoreLinks: a.StoreLinks, Moyu: c.moyu, Letmoe: c.letmoe,
		Pool: a.Pool, Redis: a.Redis, CDN: a.cdn(),
	})
}

// newCatalogSyncs are the jobs that keep the forum's rows in step with catalog.
func (a *App) newCatalogSyncs(c *clients, jobs *jobDeps) {
	works := galgameRepo.NewWorks(a.Pool)
	jobs.claims = catalogsync.NewClaimEventSync(c.catalog, works, a.Redis)
	jobs.revisions = catalogsync.NewEditRevisionSync(c.catalog, c.works, works, a.Redis)
	jobs.contributors = catalogsync.NewContributorSync(c.catalog, works, a.Redis)
	jobs.merges = mergeService.NewSync(c.works, mergeRepo.NewFolds(a.Pool), a.Redis)
	jobs.mirror = catalogsync.NewMirror(c.works, works, a.Redis, jobs.merges)
}

func (a *App) newRatings(c *clients, forgetPlaytimes func(ctx context.Context, userID int), jobs *jobDeps) *ratingapiv1.Service {
	store := ratingRepo.NewStore(a.Pool)
	workFate := func(ctx context.Context, workID int64) (string, error) {
		absence, appErr := c.works.WorkAbsence(ctx, workID)
		switch {
		case appErr != nil:
			return "", appErr
		case absence.Deleted != nil:
			return ratingRepo.HeldDeleted, nil
		case absence.MovedTo != 0:
			return ratingRepo.HeldMerged, nil
		}
		return "", nil
	}
	mirror := ratingService.NewRatingMirror(c.catalog, store, a.Redis, a.ownClients()).
		WithWorkFate(workFate).
		WithCurrentRating(c.catalog.CurrentRating)
	jobs.ratings = mirror
	jobs.heldRatings = ratingService.NewHeldRatingSweep(c.users, store).
		WithRestoredWorks(workFate, c.catalog.CurrentRating)

	return ratingapiv1.New(ratingapiv1.Deps{
		Store:         store,
		Rows:          c.works,
		Works:         workrepr.NewHydrator(c.works, a.Pool, a.cdn()),
		Users:         c.users,
		Check:         a.TrustCheck,
		Scan:          a.TrustScan,
		Award:         a.Award,
		Notify:        rating.NotifyLiked,
		Sync:          ratingService.NewPlaytimeService(c.works, c.catalog).SyncWorkState,
		Catalog:       c.catalog,
		Mirror:        mirror.Row,
		RecordWritten: forgetPlaytimes,
		CDN:           a.cdn(),
	})
}

// ownClients are the OAuth clients whose users write here, on the web or in an App.
func (a *App) ownClients() []string {
	return append([]string{a.Config.OAuth.ClientID}, a.Config.Bearer.ClientIDs...)
}

// claimOnPublish indexes a work once somebody publishes a resource for it.
func claimOnPublish(catalog *catalogclient.Client) resourceapiv1.ClaimFunc {
	return func(ctx context.Context, token string, workID int64) *errors.AppError {
		if !catalog.Configured() {
			return nil
		}
		_, err := catalogsync.AdoptAndPublish(ctx, catalog, token, workID)
		return err
	}
}

func (a *App) newResources() *resourceapiv1.Service {
	if !a.serves() {
		return nil
	}
	return resourceapiv1.New(
		resourceRepo.NewStore(a.Pool),
		galgameRepo.NewWorks(a.Pool),
		a.UserClient,
		a.contentConverter(),
		a.TrustCheck,
		a.TrustScan,
		a.Award,
		func() resourceapiv1.Catalog { return a.ResourceCatalog },
		func() resourceapiv1.ClaimFunc { return a.ResourceClaim },
		func() resourceapiv1.ShareChecker { return a.ResourceChecker },
		a.StoreLinks,
		a.cdn(),
	)
}

func (a *App) newMerges() *mergeapiv1.Service {
	if a.Pool == nil {
		return mergeapiv1.New(nil)
	}
	return mergeapiv1.New(mergeRepo.NewFolds(a.Pool))
}

func (a *App) newQuizzes() *quizapiv1.Service {
	if !a.serves() {
		return nil
	}
	return quizapiv1.New(quizRepo.NewStore(a.Pool), a.UserClient, a.contentConverter(), a.TrustCheck, a.TrustScan, a.Award,
		func() quizapiv1.Catalog { return a.QuizCatalog }, a.Settings, a.cdn())
}
