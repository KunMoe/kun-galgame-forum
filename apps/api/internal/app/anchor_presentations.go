package app

import (
	activityapiv1 "kun-galgame-api/internal/platform/activity/apiv1"
	activitypush "kun-galgame-api/internal/platform/activity/push"
	pushRepo "kun-galgame-api/internal/platform/activity/push/repository"
	"kun-galgame-api/pkg/communityclient"
	"kun-galgame-api/pkg/userclient"

	"github.com/jackc/pgx/v5/pgxpool"
)

func startAnchorPresentations(pool *pgxpool.Pool, community *communityclient.Client, users *userclient.Client, catalog activityapiv1.Catalog, cdn, redirectURI string) func() {
	return activitypush.NewPresenter(pushRepo.NewStore(pool), community, users, catalog, cdn, activitypush.Origin(redirectURI)).Start()
}
