package app

import (
	"kun-galgame-api/internal/infrastructure/database"
	draftapiv1 "kun-galgame-api/internal/platform/topic/draft/apiv1"
	draftRepo "kun-galgame-api/internal/platform/topic/draft/repository"
)

func (a *App) newTopicV1Drafts() *draftapiv1.Drafts {
	var drafts *draftRepo.TopicDraftRepository
	if a.DB != nil {
		drafts = draftRepo.NewTopicDraftRepository(database.PoolOf(a.DB))
	}
	return draftapiv1.NewDrafts(drafts)
}
