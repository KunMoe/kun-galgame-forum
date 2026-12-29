package app

import (
	mergeapiv1 "kun-galgame-api/internal/platform/galgame/merge/apiv1"
	mergeRepo "kun-galgame-api/internal/platform/galgame/merge/repository"
)

func (a *App) newWorkMergeFoldV1() *mergeapiv1.Service {
	if a.Pool == nil {
		return mergeapiv1.New(nil)
	}
	return mergeapiv1.New(mergeRepo.NewFolds(a.Pool))
}
