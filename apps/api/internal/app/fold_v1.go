package app

import (
	mergeapiv1 "kun-galgame-api/internal/platform/galgame/merge/apiv1"
	galgameRepo "kun-galgame-api/internal/platform/galgame/repository"
)

func (a *App) newWorkMergeFoldV1() *mergeapiv1.Service {
	if a.DB == nil {
		return mergeapiv1.New(nil)
	}
	return mergeapiv1.New(galgameRepo.NewGalgameMergeRepository(a.DB))
}
