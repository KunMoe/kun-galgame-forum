package app

import (
	"kun-galgame-api/internal/infrastructure/httpapi"
	activityapiv1 "kun-galgame-api/internal/platform/activity/apiv1"
	activityRepo "kun-galgame-api/internal/platform/activity/repository"
	"kun-galgame-api/internal/platform/content"
	"kun-galgame-api/pkg/communityclient"
	"kun-galgame-api/pkg/imageclient"
	"kun-galgame-api/pkg/userclient"

	"gorm.io/gorm"
)

func newActivityV1(db *gorm.DB, catalog activityapiv1.Catalog, users *userclient.Client, community *communityclient.Client, images func([]string) map[string]imageclient.ImageMeta, cdn string) *activityapiv1.Service {
	convert := &content.Converter{CDNBase: cdn, SiteBase: httpapi.SiteOrigin, Images: images, Users: users.Users}
	return activityapiv1.New(activityRepo.NewActivityRepository(db), catalog, users, community, convert, cdn)
}
