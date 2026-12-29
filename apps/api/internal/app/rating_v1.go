package app

import (
	"context"

	"kun-galgame-api/internal/platform/galgame/client"
	ratingapiv1x "kun-galgame-api/internal/platform/galgame/rating/apiv1"
	galgameRepo "kun-galgame-api/internal/platform/galgame/repository"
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
) *ratingapiv1x.Service {
	helpers := galgameService.InteractionHelpers{}
	return ratingapiv1x.New(ratingapiv1x.Deps{
		Store:         galgameRepo.NewRatingStore(db),
		Rows:          galgame,
		Works:         workrepr.NewHydrator(galgame, db, cdn),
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

func ratingCatalog(c *catalogclient.Client) ratingapiv1x.Catalog {
	if c == nil {
		return nil
	}
	return c
}
