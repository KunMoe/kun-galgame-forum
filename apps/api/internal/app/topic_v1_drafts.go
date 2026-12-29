package app

import (
	draftapiv1 "kun-galgame-api/internal/platform/topic/draft/apiv1"
	draftRepo "kun-galgame-api/internal/platform/topic/draft/repository"
)

func (a *App) newTopicV1Drafts() *draftapiv1.Drafts {
	var drafts *draftRepo.TopicDraftRepository
	if a.Pool != nil {
		drafts = draftRepo.NewTopicDraftRepository(a.Pool)
	}
	return draftapiv1.NewDrafts(drafts)
}
