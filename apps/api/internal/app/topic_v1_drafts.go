package app

import (
	draftapiv1 "kun-galgame-api/internal/platform/topic/draft/apiv1"
	draftRepo "kun-galgame-api/internal/platform/topic/draft/repository"
)

func (a *App) newTopicV1Drafts() *draftapiv1.Drafts {
	var drafts *draftRepo.TopicDraftRepository
	if a.DB != nil {
		drafts = draftRepo.NewTopicDraftRepository(a.DB)
	}
	return draftapiv1.NewDrafts(drafts)
}
