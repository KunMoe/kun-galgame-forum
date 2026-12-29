package push

import (
	"context"
	"testing"

	activityapiv1 "kun-galgame-api/internal/platform/activity/apiv1"
	pushRepo "kun-galgame-api/internal/platform/activity/push/repository"
	"kun-galgame-api/internal/platform/galgame/client"
	"kun-galgame-api/pkg/communityclient"
	legacyErrors "kun-galgame-api/pkg/errors"
	"kun-galgame-api/pkg/userclient"

	"github.com/jackc/pgx/v5/pgxpool"
)

type stubPresentationUsers struct{}

func (stubPresentationUsers) Users(context.Context, []int) (map[int]userclient.User, error) {
	return map[int]userclient.User{}, nil
}

type stubPresentationCatalog struct{}

func (stubPresentationCatalog) CatalogRowsByWorkIDs(context.Context, []int, string, string) (map[int]client.CatalogWorkListItem, *legacyErrors.AppError) {
	return map[int]client.CatalogWorkListItem{}, nil
}

func TestPresenterStartNoOpWithoutHTTPSOrigin(t *testing.T) {
	cm := communityclient.New(communityclient.Config{BaseURL: "https://community.example", ClientID: "c", ClientSecret: "s"})
	p := NewPresenter(pushRepo.NewStore(&pgxpool.Pool{}), cm, stubPresentationUsers{}, stubPresentationCatalog{}, "", Origin("http://127.0.0.1:2334/api/auth/callback"))
	if p.Ready() {
		t.Fatal("http origin must not start the presenter")
	}
	p.Start()()
}

func TestPresenterStartNoOpUnconfiguredCommunity(t *testing.T) {
	cm := communityclient.New(communityclient.Config{BaseURL: "https://community.example"})
	p := NewPresenter(pushRepo.NewStore(&pgxpool.Pool{}), cm, stubPresentationUsers{}, stubPresentationCatalog{}, "", "https://www.kungal.com")
	if p.Ready() {
		t.Fatal("unconfigured community must not start the presenter")
	}
	p.Start()()
}

var (
	_ activityapiv1.Users   = stubPresentationUsers{}
	_ activityapiv1.Catalog = stubPresentationCatalog{}
)
