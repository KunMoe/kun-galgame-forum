package repository

import (
	"context"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/activity/repository/sqlcgen"
	topicRepo "kun-galgame-api/internal/platform/topic/repository"
)

type TopicCardRow struct {
	topicRepo.TopicKeysetRow
	Excerpt string
}

func (r *ActivityRepository) TopicCards(ctx context.Context, ids []int) (map[int]TopicCardRow, error) {
	read := func(ctx context.Context, ids []int) ([]TopicCardRow, error) {
		return database.Rows[TopicCardRow](ctx, r.pool, `SELECT `+topicRepo.RowColumns(`t`, topicRepo.SortBy{})+`, SUBSTRING(t.content, 1, 300) AS excerpt
			FROM topic t WHERE t.id = ANY($1::int[])`, ids)
	}
	return index(ctx, ids, read, func(row TopicCardRow) (int, TopicCardRow) { return row.ID, row })
}

type TopicTimesRow = sqlcgen.ListTopicTimesRow

func (r *ActivityRepository) TopicTimes(ctx context.Context, ids []int) (map[int]TopicTimesRow, error) {
	return index(ctx, ids, r.q.ListTopicTimes, func(row TopicTimesRow) (int, TopicTimesRow) { return row.ID, row })
}

type ReplyExcerptRow = sqlcgen.ListTopRepliesRow

func (r *ActivityRepository) TopReplies(ctx context.Context, topicIDs []int) (map[int]ReplyExcerptRow, error) {
	return index(ctx, topicIDs, r.q.ListTopReplies, func(row ReplyExcerptRow) (int, ReplyExcerptRow) { return row.TopicID, row })
}

func (r *ActivityRepository) BestAnswers(ctx context.Context, topicIDs []int) (map[int]ReplyExcerptRow, error) {
	return index(ctx, topicIDs, r.q.ListBestAnswers, func(row sqlcgen.ListBestAnswersRow) (int, ReplyExcerptRow) {
		return row.TopicID, ReplyExcerptRow(row)
	})
}

type LatestRow = sqlcgen.ListLatestReplyOrCommentRow

func (r *ActivityRepository) LatestReplyOrComment(ctx context.Context, topicIDs []int) (map[int]LatestRow, error) {
	return index(ctx, topicIDs, r.q.ListLatestReplyOrComment, func(row LatestRow) (int, LatestRow) { return row.TopicID, row })
}

type UpvoteRow = sqlcgen.ListLatestUpvotesRow

func (r *ActivityRepository) LatestUpvotes(ctx context.Context, topicIDs []int) (map[int]UpvoteRow, error) {
	return index(ctx, topicIDs, r.q.ListLatestUpvotes, func(row UpvoteRow) (int, UpvoteRow) { return row.TopicID, row })
}

type ReactionRow = sqlcgen.SampleReactionsRow

func (r *ActivityRepository) ReactionSamples(ctx context.Context, topicIDs []int) ([]ReactionRow, error) {
	if len(topicIDs) == 0 {
		return nil, nil
	}
	return r.q.SampleReactions(ctx, topicIDs)
}

type ReplyContext = sqlcgen.ListReplyContextsRow

func (r *ActivityRepository) ReplyContexts(ctx context.Context, ids []int) (map[int]ReplyContext, error) {
	return index(ctx, ids, r.q.ListReplyContexts, func(row ReplyContext) (int, ReplyContext) { return row.ID, row })
}

type QuotedRow = sqlcgen.ListVisibleRepliesRow

func (r *ActivityRepository) VisibleReplies(ctx context.Context, ids []int) (map[int]QuotedRow, error) {
	return index(ctx, ids, r.q.ListVisibleReplies, func(row QuotedRow) (int, QuotedRow) { return row.ID, row })
}

type CommentContext = sqlcgen.ListCommentContextsRow

func (r *ActivityRepository) CommentContexts(ctx context.Context, ids []int) (map[int]CommentContext, error) {
	return index(ctx, ids, r.q.ListCommentContexts, func(row CommentContext) (int, CommentContext) { return row.ID, row })
}

type BestAnswerContext = sqlcgen.ListBestAnswerContextsRow

func (r *ActivityRepository) BestAnswerContexts(ctx context.Context, topicIDs []int) (map[int]BestAnswerContext, error) {
	return index(ctx, topicIDs, r.q.ListBestAnswerContexts, func(row BestAnswerContext) (int, BestAnswerContext) { return row.TopicID, row })
}

type WorkRow = sqlcgen.ListPublishedWorksRow

func (r *ActivityRepository) PublishedWorks(ctx context.Context, workIDs []int) (map[int]WorkRow, error) {
	return index(ctx, workIDs, r.q.ListPublishedWorks, func(row WorkRow) (int, WorkRow) { return row.ID, row })
}

type ToolsetParent = sqlcgen.ListToolsetParentsRow

func (r *ActivityRepository) ToolsetParents(ctx context.Context, resourceIDs []int) (map[int]ToolsetParent, error) {
	return index(ctx, resourceIDs, r.q.ListToolsetParents, func(row ToolsetParent) (int, ToolsetParent) { return row.ID, row })
}
