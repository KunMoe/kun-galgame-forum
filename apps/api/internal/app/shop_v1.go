package app

import (
	"context"

	shopapiv1 "kun-galgame-api/internal/platform/shop/apiv1"
	"kun-galgame-api/internal/platform/user/repository"
)

func (a *App) newShopV1() *shopapiv1.Service {
	if a.UserClient == nil {
		return nil
	}
	state := a.UserState
	if state == nil && a.Pool != nil {
		state = repository.NewStateRepository(a.Pool)
	}
	var mirror func(ctx context.Context, userID, balance int) error
	if state != nil {
		mirror = state.SetMoemoepoint
	}
	return shopapiv1.New(a.UserClient, mirror)
}
