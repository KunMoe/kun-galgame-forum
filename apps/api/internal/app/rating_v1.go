package app

import (
	"context"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/galgame/client"
	ratingapiv1 "kun-galgame-api/internal/platform/galgame/rating/apiv1"
	ratingRepo "kun-galgame-api/internal/platform/galgame/rating/repository"
	galgameService "kun-galgame-api/internal/platform/galgame/service"
	"kun-galgame-api/internal/platform/galgame/workrepr"
	"kun-galgame-api/internal/platform/moemoepoint"
	"kun-galgame-api/internal/platform/trust/gate"
	"kun-galgame-api/pkg/catalogclient"
	"kun-galgame-api/pkg/userclient"

	"gorm.io/gorm"
)

func newRatingV1(
	db *gorm.DB,
	galgame *client.GalgameClient,
	users *userclient.Client,
	check *gate.CheckService,
	scan *gate.ScanService,
	playtime *galgameService.PlaytimeService,
	catalog *catalogclient.Client,
	mirror *galgameService.RatingMirror,
	recordWritten func(ctx context.Context, userID int),
	cdn string,
) *ratingapiv1.Service {
	helpers := galgameService.InteractionHelpers{}
	return ratingapiv1.New(ratingapiv1.Deps{
		Store:         ratingRepo.NewStore(database.PoolOf(db)),
		Rows:          galgame,
		Works:         workrepr.NewHydrator(galgame, database.PoolOf(db), cdn),
		Users:         users,
		Check:         check,
		Scan:          scan,
		Award:         moemoepoint.Award,
		Notify:        helpers.CreateRatingLikedMessage,
		Sync:          playtime.SyncWorkState,
		Catalog:       ratingCatalog(catalog),
		Mirror:        mirror.Row,
		RecordWritten: recordWritten,
		CDN:           cdn,
	})
}

func ratingCatalog(c *catalogclient.Client) ratingapiv1.Catalog {
	if c == nil {
		return nil
	}
	return c
}
