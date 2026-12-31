package apiv1

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/markdown"
	"kun-galgame-api/internal/platform/moemoepoint"
	aiRepo "kun-galgame-api/internal/platform/topic/ai/repository"
	"kun-galgame-api/internal/platform/topic/model"
	"kun-galgame-api/internal/platform/topic/repository"
	"kun-galgame-api/internal/platform/topic/topicrepr"
	"kun-galgame-api/pkg/problem"
)

func (w *Writes) createTopic(ctx context.Context, in *createTopicInput) (*createTopicOutput, error) {
	if !w.ready() || w.accounts == nil {
		return nil, problem.Internal(ErrUnconfigured)
	}
	user := w.caller(ctx)
	title := trimTitle(in.Body.Title)
	body := markdown.NormalizeStoredContent(in.Body.ContentMarkdown)
	var fields []problem.FieldError
	if title == "" {
		fields = append(fields, TooShort("/title"))
	}
	if strings.TrimSpace(in.Body.ContentMarkdown) == "" {
		fields = append(fields, TooShort("/content_markdown"))
	}
	requested, _ := topicrepr.NormalizeSectionKey(string(in.Body.Sections[0]))
	access := accessFields{scope: in.Body.AccessScope, roles: in.Body.AccessRoles, users: in.Body.AccessUserIDs}
	fields = append(fields, accessErrors(access)...)
	if len(fields) > 0 {
		return nil, httpapi.ValidationFailed(fields...)
	}

	var covers model.ImageTokens
	if in.Body.CoverImageHashes == nil {
		covers = deriveCovers(body)
	} else {
		covers = CoversFromHashes(*in.Body.CoverImageHashes)
	}
	grants := grantsFromAccess(access, user.ID)
	moderation := topicModerationText(title, body)
	verdict, p := w.rejectContent(ctx, moderation, user.ID)
	if p != nil {
		return nil, p
	}
	token := ""
	if in.Body.ClassificationToken != nil {
		token = *in.Body.ClassificationToken
	}
	decision := w.decideSection(ctx, user.ID, title, body, token, requested)
	rules, err := w.reads.taxonomy.FindSectionRules(ctx, []string{decision.section})
	if err != nil {
		return nil, problem.Internal(err)
	}
	rule, ok := rules[decision.section]
	if !ok {
		return nil, problem.Internal(fmt.Errorf("topic section %q is missing", decision.section))
	}
	if rule.IsArchived {
		return nil, httpapi.ValidationFailed(sectionArchived("/sections/0"))
	}
	consume := rule.CostsMoemoepoint
	nsfw := in.Body.IsNSFW || decision.isNSFW || w.hasExplicitImages(body, covers)

	var awards []pendingAward
	var topicID int
	err = w.reads.Topics.InTx(ctx, func(tx *repository.Tx) error {
		balance, err := w.accounts.LockBalance(ctx, tx.Conn(), user.ID)
		if err != nil {
			return err
		}
		todayCount, err := tx.CountTodayTopicsByUser(ctx, user.ID)
		if err != nil {
			return err
		}
		limit := balance/moemoepoint.DailyTopicPerMoemoepoint + 1
		if todayCount >= int64(limit) {
			return dailyLimitReached(limit)
		}
		if consume && balance < moemoepoint.CostConsumeSection {
			return MoemoepointInsufficient(moemoepoint.CostConsumeSection)
		}
		topic := &model.Topic{
			AccessScope:          in.Body.AccessScope,
			Title:                title,
			Content:              body,
			Category:             rule.LegacyCategory,
			IsNSFW:               nsfw,
			IsEntityCoverBlurred: in.Body.IsEntityCoverBlurred,
			UserID:               user.ID,
			CoverImages:          covers,
		}
		if err := tx.CreateTopic(ctx, topic); err != nil {
			return err
		}
		if err := tx.ReplaceAccessGrants(ctx, topic.ID, grants); err != nil {
			return err
		}
		if err := tx.ReplaceSectionRelations(ctx, topic.ID, []int{rule.ID}); err != nil {
			return err
		}
		if decision.source != "" {
			if err := aiRepo.On(tx.Conn()).SaveClassification(ctx, aiRepo.TopicClassification{
				TopicID: topic.ID, Section: decision.section, Source: decision.source,
				Model: w.ai.ClassifyModel(), Reason: decision.reason,
			}); err != nil {
				return err
			}
		}
		if err := tx.WatchOwnTopic(ctx, user.ID, topic.ID); err != nil {
			return err
		}
		if err := w.notifyTopicMentions(ctx, tx, user.ID, topic.ID, body); err != nil {
			return err
		}
		topicID = topic.ID
		awards = append(awards, topicCreatedAward(user.ID, topic.ID, consume))
		return nil
	})
	if err != nil {
		return nil, problem.From(err)
	}
	w.flushAwards(awards)
	w.scanTopic(verdict, topicID, user.ID, moderation)
	w.ai.Summarize(topicID, title, body)

	topic, p := w.loadTopic(ctx, topicID)
	if p != nil {
		return nil, p
	}
	out, p := w.reads.buildTopic(ctx, topic, user)
	if p != nil {
		return nil, p
	}
	return &createTopicOutput{
		Location: "/api/v1/topics/" + strconv.Itoa(topicID),
		Body:     *out,
	}, nil
}
