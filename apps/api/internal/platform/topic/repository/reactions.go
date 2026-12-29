package repository

import (
	"context"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/topic/repository/sqlcgen"
)

const reactionSampleCap = 10

type ReactionSample struct {
	OwnerID  int
	Reaction string
	UserID   int
	Count    int
	FirstAt  time.Time
}

func (r *TopicRepository) SampleTopicReactions(ctx context.Context, topicIDs []int) ([]ReactionSample, error) {
	return sampleReactions(ctx, r.pool, `topic_reaction`, `topic_id`, topicIDs)
}

func (r *ReplyRepository) SampleReplyReactions(ctx context.Context, replyIDs []int) ([]ReactionSample, error) {
	return sampleReactions(ctx, r.pool, `topic_reply_reaction`, `topic_reply_id`, replyIDs)
}

func sampleReactions(ctx context.Context, db database.Conn, table, ownerCol string, ownerIDs []int) ([]ReactionSample, error) {
	if len(ownerIDs) == 0 {
		return []ReactionSample{}, nil
	}
	return database.Rows[ReactionSample](ctx, db, `
		SELECT owner_id, reaction, user_id, count, first_at FROM (
			SELECT `+ownerCol+` AS owner_id, reaction, user_id,
				row_number() OVER (PARTITION BY `+ownerCol+`, reaction ORDER BY created, user_id) AS rn,
				count(*) OVER (PARTITION BY `+ownerCol+`, reaction) AS count,
				min(created) OVER (PARTITION BY `+ownerCol+`, reaction) AS first_at
			FROM `+table+` WHERE `+ownerCol+` = ANY($1::int[])
		) t WHERE rn <= $2 ORDER BY owner_id, first_at, reaction, rn`, ownerIDs, reactionSampleCap)
}

func (r *ReplyRepository) GetUserRepliesReactions(ctx context.Context, replyIDs []int, userID int) (map[int][]string, error) {
	out := map[int][]string{}
	if userID <= 0 || len(replyIDs) == 0 {
		return out, nil
	}
	rows, err := r.q.ListUserReplyReactions(ctx, sqlcgen.ListUserReplyReactionsParams{UserID: userID, ReplyIds: replyIDs})
	for _, row := range rows {
		out[row.TopicReplyID] = append(out[row.TopicReplyID], row.Reaction)
	}
	return out, err
}

type EngageHistoryRow = sqlcgen.ListTopicReactionsRow

type EngageHistoryPos struct {
	Created time.Time
	ID      int
}

// Before is the position as query parameters; nil starts from the newest.
func (p *EngageHistoryPos) Before() (*time.Time, int) {
	if p == nil {
		return nil, 0
	}
	return &p.Created, p.ID
}

func (r *TopicRepository) ListTopicReactionsKeyset(ctx context.Context, topicID, limit int, pos *EngageHistoryPos) ([]EngageHistoryRow, error) {
	at, id := pos.Before()
	return r.q.ListTopicReactions(ctx, sqlcgen.ListTopicReactionsParams{TopicID: topicID, BeforeCreated: at, BeforeID: id, PageLimit: limit + 1})
}

func (r *TopicRepository) ListTopicUpvotesKeyset(ctx context.Context, topicID, limit int, pos *EngageHistoryPos) ([]EngageHistoryRow, error) {
	at, id := pos.Before()
	rows, err := r.q.ListTopicUpvotes(ctx, sqlcgen.ListTopicUpvotesParams{TopicID: topicID, BeforeCreated: at, BeforeID: id, PageLimit: limit + 1})
	return historyOf(rows), err
}

func (r *ReplyRepository) ListReplyReactionsKeyset(ctx context.Context, replyID, limit int, pos *EngageHistoryPos) ([]EngageHistoryRow, error) {
	at, id := pos.Before()
	rows, err := r.q.ListReplyReactions(ctx, sqlcgen.ListReplyReactionsParams{ReplyID: replyID, BeforeCreated: at, BeforeID: id, PageLimit: limit + 1})
	return historyOf(rows), err
}

func historyOf[T sqlcgen.ListTopicUpvotesRow | sqlcgen.ListReplyReactionsRow](rows []T) []EngageHistoryRow {
	out := make([]EngageHistoryRow, len(rows))
	for i, row := range rows {
		out[i] = EngageHistoryRow(row)
	}
	return out
}
