package app

import (
	"context"
	"errors"
	"strconv"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/content"
	"kun-galgame-api/internal/platform/galgame/client"
	workapiv1 "kun-galgame-api/internal/platform/galgame/work/apiv1"
	msgRepo "kun-galgame-api/internal/platform/message/repository"
	"kun-galgame-api/internal/platform/moemoepoint"
	wallapiv1 "kun-galgame-api/internal/platform/wall/apiv1"
	wallRepo "kun-galgame-api/internal/platform/wall/repository"
	websiteapiv1 "kun-galgame-api/internal/platform/website/apiv1"
	websiteRepo "kun-galgame-api/internal/platform/website/repository"
	"kun-galgame-api/pkg/catalogclient"
	"kun-galgame-api/pkg/communityclient"
	"kun-galgame-api/pkg/imageclient"
	"kun-galgame-api/pkg/userclient"

	"gorm.io/gorm"
)

func newWallV1(
	db *gorm.DB,
	community *communityclient.Client,
	users *userclient.Client,
	galgame *client.GalgameClient,
	catalog *catalogclient.Client,
	images func(hashes []string) map[string]imageclient.ImageMeta,
	cdn string,
) *wallapiv1.Service {
	convert := &content.Converter{CDNBase: cdn, SiteBase: httpapi.SiteOrigin, Images: images, Users: users.Users}
	resolve := func(ctx context.Context, workID int) (bool, error) {
		_, found, _, appErr := galgame.CatalogWorkDetail(ctx, workID)
		if appErr != nil {
			return false, appErr
		}
		return found, nil
	}
	exist := func(ctx context.Context, workIDs []int) (map[int]bool, error) {
		rows, appErr := galgame.CatalogRowsByWorkIDs(ctx, workIDs, "", "all")
		if appErr != nil {
			return nil, appErr
		}
		out := make(map[int]bool, len(rows))
		for id := range rows {
			out[id] = true
		}
		return out, nil
	}
	works := func(ctx context.Context, workIDs []int) (map[int]repr.WorkRef, error) {
		rows, appErr := galgame.CatalogRowsByWorkIDs(ctx, workIDs, "names,covers", "all")
		if appErr != nil {
			return nil, appErr
		}
		out := make(map[int]repr.WorkRef, len(rows))
		for id := range rows {
			row := rows[id]
			out[id] = workapiv1.WorkRefOf(ctx, &row, cdn)
		}
		return out, nil
	}
	walkthrough := func(ctx context.Context, id int) (int, bool, bool, error) {
		w, found, appErr := galgame.CatalogWalkthrough(ctx, strconv.Itoa(id))
		if appErr != nil {
			return 0, false, false, appErr
		}
		if !found {
			return 0, false, false, nil
		}
		workID, err := strconv.Atoi(w.WorkID)
		if err != nil {
			return 0, false, false, err
		}
		return workID, w.WorkContentLimit != "sfw", true, nil
	}
	collection := func(ctx context.Context, id int) (int, bool, bool, error) {
		folder, err := catalog.PublicFolder(ctx, int64(id))
		if errors.Is(err, catalogclient.ErrNotFound) {
			return 0, false, false, nil
		}
		if err != nil {
			return 0, false, false, err
		}
		return int(folder.OwnerUID), folder.ContentRating == "r18", true, nil
	}
	return wallapiv1.New(wallRepo.NewStore(database.PoolOf(db)), community, users, convert, resolve, exist, moemoepoint.Award, cdn).
		WithWalkthroughs(walkthrough).
		WithCollections(collection).
		WithFollowing(msgRepo.NewMessageRepository(database.PoolOf(db)).MarkCommunityThreadRead, works,
			websiteapiv1.New(websiteRepo.NewStore(database.PoolOf(db)), users, images, cdn).SummariesByIDs)
}
