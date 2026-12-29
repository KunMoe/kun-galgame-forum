package app

import (
	topicapiv1 "kun-galgame-api/internal/platform/topic/apiv1"
	draftapiv1 "kun-galgame-api/internal/platform/topic/draft/apiv1"
	draftRepo "kun-galgame-api/internal/platform/topic/draft/repository"
	lotteryapiv1 "kun-galgame-api/internal/platform/topic/lottery/apiv1"
	lotteryRepo "kun-galgame-api/internal/platform/topic/lottery/repository"
	moderationapiv1 "kun-galgame-api/internal/platform/topic/moderation/apiv1"
	pollapiv1 "kun-galgame-api/internal/platform/topic/poll/apiv1"
	pollRepo "kun-galgame-api/internal/platform/topic/poll/repository"
	topicRepo "kun-galgame-api/internal/platform/topic/repository"
	sectionapiv1 "kun-galgame-api/internal/platform/topic/section/apiv1"
	sectionRepo "kun-galgame-api/internal/platform/topic/section/repository"
)

func (a *App) newTopics() *topicapiv1.Service {
	if !a.serves() {
		return nil
	}
	return topicapiv1.New(
		topicRepo.NewTopicListRepository(a.Pool),
		topicRepo.NewTopicRepository(a.Pool),
		topicRepo.NewTopicTaxonomyRepository(a.Pool),
		topicRepo.NewReplyRepository(a.Pool),
		topicRepo.NewCommentRepository(a.Pool),
		a.UserClient,
		a.contentConverter(),
		a.Settings,
		a.cdn(),
	)
}

func (a *App) newTopicWrites(reads *topicapiv1.Service) *topicapiv1.Writes {
	return topicapiv1.NewWrites(reads, a.UserState, a.TrustCheck, a.TrustScan, a.Award, a.Notifier, a.TopicAI, a.ImageMeta)
}

func (a *App) newTopicInteractions(reads *topicapiv1.Service) *topicapiv1.Interactions {
	return topicapiv1.NewInteractions(reads, a.Notifier, a.Award)
}

func (a *App) newPolls(reads *topicapiv1.Service) *pollapiv1.Polls {
	return pollapiv1.NewPolls(reads, pollRepo.NewPollRepository(a.Pool), a.TrustCheck, a.TrustScan, a.Notifier)
}

func (a *App) newLotteries(reads *topicapiv1.Service) *lotteryapiv1.Lotteries {
	if a.LotteryService != nil {
		a.LotteryService.SetAward(a.Award)
	}
	return lotteryapiv1.NewLotteries(reads, a.LotteryService, a.TrustCheck, a.TrustScan, a.Award, a.ImageMeta)
}

func (a *App) newDrafts() *draftapiv1.Drafts {
	return draftapiv1.NewDrafts(draftRepo.NewTopicDraftRepository(a.Pool))
}

func (a *App) newTopicModeration(reads *topicapiv1.Service) *moderationapiv1.AdminTopics {
	var lotteries *lotteryRepo.LotteryRepository
	if a.LotteryService != nil {
		lotteries = a.LotteryService.Repo()
	}
	return moderationapiv1.NewAdminTopics(reads, lotteries, a.Award)
}

func (a *App) newSections() *sectionapiv1.Service {
	if !a.serves() {
		return nil
	}
	return sectionapiv1.New(sectionRepo.NewSectionRepository(a.Pool), a.UserClient, a.ImageMeta, a.cdn())
}
