package app

import (
	"kun-galgame-api/internal/infrastructure/httpapi"
	activityapiv1 "kun-galgame-api/internal/platform/activity/apiv1"
	activitypush "kun-galgame-api/internal/platform/activity/push"
	pushRepo "kun-galgame-api/internal/platform/activity/push/repository"
	activityRepo "kun-galgame-api/internal/platform/activity/repository"
	"kun-galgame-api/internal/platform/community/anchor"
	"kun-galgame-api/internal/platform/content"
	galgameRepo "kun-galgame-api/internal/platform/galgame/repository"
	"kun-galgame-api/internal/platform/galgame/workrepr"
	rankingapiv1 "kun-galgame-api/internal/platform/ranking/apiv1"
	rankingRepo "kun-galgame-api/internal/platform/ranking/repository"
	searchapiv1 "kun-galgame-api/internal/platform/search/apiv1"
	searchRepo "kun-galgame-api/internal/platform/search/repository"
	topicapiv1 "kun-galgame-api/internal/platform/topic/apiv1"
)

func (a *App) newActivities(c *clients) *activityapiv1.Service {
	convert := &content.Converter{CDNBase: a.cdn(), SiteBase: httpapi.SiteOrigin, Images: a.ImageMeta, Users: c.users.Users}
	return activityapiv1.New(activityRepo.NewActivityRepository(a.Pool), c.works, c.users, c.community, convert, a.cdn()).
		WithCollections(a.Galgame.Collections.CollectionSummariesByID)
}

// newActivityPushes tell the community service what happened here and what the
// things people comment on look like.
func (a *App) newActivityPushes(c *clients) (*activitypush.Pusher, *activitypush.Presenter) {
	origin := activitypush.Origin(a.Config.OAuth.RedirectURI)
	outbox := pushRepo.NewStore(a.Pool)
	return activitypush.New(outbox, c.community, a.ActivityV1, origin),
		activitypush.NewPresenter(outbox, c.community, c.users, c.works, a.cdn(), origin)
}

func (a *App) newRankings(c *clients, topics *topicapiv1.Service) *rankingapiv1.Service {
	repo := rankingRepo.NewRankingRepository(a.Pool, galgameRepo.NewLists(a.Pool).RatingPriorMean)
	return rankingapiv1.New(repo, c.users, c.works, topics, a.cdn()).
		WithRatedWorks(c.works, workrepr.NewHydrator(c.works, a.Pool, a.cdn()))
}

func (a *App) newSearch(c *clients, topics *topicapiv1.Service, anchors *anchor.Resolver) *searchapiv1.Service {
	return searchapiv1.New(searchapiv1.Deps{
		Repo: searchRepo.NewSearchRepository(a.Pool), Topics: topics, Users: c.users, Galgame: c.works,
		Works: workrepr.NewHydrator(c.works, a.Pool, a.cdn()), Community: c.community, Anchors: anchors, CDN: a.cdn(),
	})
}
