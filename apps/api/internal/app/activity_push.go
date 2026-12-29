package app

import (
	activityapiv1 "kun-galgame-api/internal/platform/activity/apiv1"
	activitypush "kun-galgame-api/internal/platform/activity/push"
	pushRepo "kun-galgame-api/internal/platform/activity/push/repository"
	"kun-galgame-api/pkg/communityclient"

	"github.com/jackc/pgx/v5/pgxpool"
)

func newActivityPush(pool *pgxpool.Pool, community *communityclient.Client, activities *activityapiv1.Service, redirectURI string) *activitypush.Pusher {
	return activitypush.New(pushRepo.NewStore(pool), community, activities, activitypush.Origin(redirectURI))
}
