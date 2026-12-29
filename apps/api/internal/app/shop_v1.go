package app

import (
	"context"

	shopapiv1 "kun-galgame-api/internal/platform/shop/apiv1"
	"kun-galgame-api/internal/platform/user/state"
)

func (a *App) newShopV1() *shopapiv1.Service {
	if a.UserClient == nil {
		return nil
	}
	accounts := a.UserState
	if accounts == nil && a.Pool != nil {
		accounts = state.New(a.Pool)
	}
	var mirror func(ctx context.Context, userID, balance int) error
	if accounts != nil {
		mirror = accounts.SetMoemoepoint
	}
	return shopapiv1.New(a.UserClient, mirror)
}
