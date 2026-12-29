package app

import (
	"kun-galgame-api/internal/infrastructure/database"
	mergeapiv1 "kun-galgame-api/internal/platform/galgame/merge/apiv1"
	mergeRepo "kun-galgame-api/internal/platform/galgame/merge/repository"
)

func (a *App) newWorkMergeFoldV1() *mergeapiv1.Service {
	if a.DB == nil {
		return mergeapiv1.New(nil)
	}
	return mergeapiv1.New(mergeRepo.NewFolds(database.PoolOf(a.DB)))
}
