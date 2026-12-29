package repository

import (
	"context"
	"fmt"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/topic/model"
	"kun-galgame-api/internal/platform/topic/repository/sqlcgen"

	"github.com/jackc/pgx/v5"
)

// Tx is what a topic write may do inside one transaction. The mini apps embed it
// in their own.
type Tx struct {
	conn database.Conn
	q    *sqlcgen.Queries
}

// On runs the same writes on whatever conn is: another module's transaction, or
// a pool, where each one commits by itself.
func On(conn database.Conn) *Tx { return &Tx{conn: conn, q: sqlcgen.New(conn)} }

func (r *TopicRepository) InTx(ctx context.Context, fn func(tx *Tx) error) error {
	return database.InTx(ctx, r.pool, func(tx pgx.Tx) error { return fn(On(tx)) })
}

// Conn hands the transaction to another module's write.
func (tx *Tx) Conn() database.Conn { return tx.conn }

func (tx *Tx) CountTodayTopicsByUser(ctx context.Context, userID int) (int64, error) {
	return tx.q.CountTopicsSince(ctx, sqlcgen.CountTopicsSinceParams{UserID: userID, Since: time.Now().Add(-24 * time.Hour)})
}

// CreateTopic fills topic with what was stored.
func (tx *Tx) CreateTopic(ctx context.Context, topic *model.Topic) (err error) {
	*topic, err = tx.q.CreateTopic(ctx, sqlcgen.CreateTopicParams{
		Title: topic.Title, Content: topic.Content, IsNSFW: topic.IsNSFW, IsEntityCoverBlurred: topic.IsEntityCoverBlurred,
		AccessScope: topic.AccessScope, Category: topic.Category, CoverImages: topic.CoverImages, UserID: topic.UserID,
	})
	return err
}

func (tx *Tx) UpdateTopicFields(ctx context.Context, topicID int, fields map[string]any) error {
	fields["updated"] = database.Now
	_, err := database.UpdateColumns(ctx, tx.conn, `topic`, topicID, fields)
	return err
}

func (tx *Tx) TouchStatusUpdateTime(ctx context.Context, topicID int, at, cutoff time.Time) error {
	return tx.q.TouchTopic(ctx, sqlcgen.TouchTopicParams{At: at, ID: topicID, Cutoff: cutoff})
}

func (tx *Tx) ApplyUpvoteCountAndTime(ctx context.Context, topicID int, at, cutoff time.Time) error {
	return tx.q.ApplyUpvote(ctx, sqlcgen.ApplyUpvoteParams{At: &at, Cutoff: cutoff, ID: topicID})
}

func (tx *Tx) ReplaceAccessGrants(ctx context.Context, topicID int, grants []model.TopicAccessGrant) error {
	if err := tx.q.DeleteGrants(ctx, topicID); err != nil {
		return err
	}
	for _, g := range grants {
		if err := tx.q.AddGrant(ctx, sqlcgen.AddGrantParams{TopicID: topicID, SubjectType: g.SubjectType, SubjectValue: g.SubjectValue}); err != nil {
			return err
		}
	}
	return nil
}

func (tx *Tx) ReplaceSectionRelations(ctx context.Context, topicID int, sectionIDs []int) error {
	if err := tx.q.DeleteSectionRelations(ctx, topicID); err != nil {
		return err
	}
	for i, id := range sectionIDs {
		if err := tx.q.AddSectionRelation(ctx, sqlcgen.AddSectionRelationParams{TopicID: topicID, SectionID: id, Position: i}); err != nil {
			return err
		}
	}
	return nil
}

func (tx *Tx) FindSectionRules(ctx context.Context, names []string) (map[string]SectionRule, error) {
	rows, err := tx.q.ListSectionRules(ctx, append([]string{}, names...))
	out := make(map[string]SectionRule, len(rows))
	for _, row := range rows {
		out[row.Name] = row
	}
	return out, err
}

func (tx *Tx) RecomputeTopicCounts(ctx context.Context, topicID int) error {
	return tx.q.RecountTopic(ctx, topicID)
}

func (tx *Tx) NextReplyFloor(ctx context.Context, topicID int) (int, error) {
	floor, err := tx.q.NextReplyFloor(ctx, topicID)
	if database.NoRows(err) {
		return 0, ErrNotFound
	}
	return floor, err
}

// CreateReply fills reply with what was stored.
func (tx *Tx) CreateReply(ctx context.Context, reply *model.TopicReply) (err error) {
	*reply, err = tx.q.CreateReply(ctx, sqlcgen.CreateReplyParams{
		Content: reply.Content, Floor: reply.Floor, UserID: reply.UserID, TopicID: reply.TopicID,
	})
	return err
}

func (tx *Tx) UpdateReplyContent(ctx context.Context, replyID int, fields map[string]any) error {
	fields["updated"] = database.Now
	_, err := database.UpdateColumns(ctx, tx.conn, `topic_reply`, replyID, fields)
	return err
}

func (tx *Tx) DeleteRepliesByIDs(ctx context.Context, ids []int) error {
	if len(ids) == 0 {
		return nil
	}
	for _, step := range []func(context.Context, []int) error{
		tx.q.DeleteCommentLikesOfReplies, tx.q.DeleteCommentsOfReplies, tx.q.DeleteReplies,
	} {
		if err := step(ctx, ids); err != nil {
			return err
		}
	}
	return nil
}

func (tx *Tx) InsertComment(ctx context.Context, replyID, topicID, userID, inReplyToUserID int, parentID *int, body string) (int, time.Time, error) {
	row, err := tx.q.CreateComment(ctx, sqlcgen.CreateCommentParams{
		Content: body, TopicID: topicID, ReplyID: replyID, UserID: userID, TargetUserID: inReplyToUserID, ParentCommentID: parentID,
	})
	return row.ID, row.CreatedAt, err
}

func (tx *Tx) DeleteComment(ctx context.Context, commentID int) error {
	return tx.q.DeleteComment(ctx, commentID)
}

func (tx *Tx) DeleteCommentLikes(ctx context.Context, commentID int) error {
	return tx.q.DeleteCommentLikes(ctx, commentID)
}

// changed reads the id of the row an idempotent write inserted or deleted.
func changed(ids []int, err error) (int, bool, error) {
	if err != nil || len(ids) == 0 {
		return 0, false, err
	}
	return ids[0], true, nil
}

func (tx *Tx) InsertCommentLike(ctx context.Context, commentID, userID int) (int, bool, error) {
	return changed(tx.q.AddCommentLike(ctx, sqlcgen.AddCommentLikeParams{CommentID: commentID, UserID: userID}))
}

func (tx *Tx) DeleteCommentLikeRow(ctx context.Context, commentID, userID int) (int, bool, error) {
	return changed(tx.q.RemoveCommentLike(ctx, sqlcgen.RemoveCommentLikeParams{CommentID: commentID, UserID: userID}))
}

func (tx *Tx) InsertTopicReaction(ctx context.Context, topicID, userID int, reaction string) (int, bool, error) {
	return changed(tx.q.AddTopicReaction(ctx, sqlcgen.AddTopicReactionParams{TopicID: topicID, UserID: userID, Reaction: reaction}))
}

func (tx *Tx) DeleteTopicReaction(ctx context.Context, topicID, userID int, reaction string) (int, bool, error) {
	return changed(tx.q.RemoveTopicReaction(ctx, sqlcgen.RemoveTopicReactionParams{TopicID: topicID, UserID: userID, Reaction: reaction}))
}

func (tx *Tx) InsertReplyReaction(ctx context.Context, replyID, userID int, reaction string) (int, bool, error) {
	return changed(tx.q.AddReplyReaction(ctx, sqlcgen.AddReplyReactionParams{ReplyID: replyID, UserID: userID, Reaction: reaction}))
}

func (tx *Tx) DeleteReplyReaction(ctx context.Context, replyID, userID int, reaction string) (int, bool, error) {
	return changed(tx.q.RemoveReplyReaction(ctx, sqlcgen.RemoveReplyReactionParams{ReplyID: replyID, UserID: userID, Reaction: reaction}))
}

func (tx *Tx) InsertTopicFavorite(ctx context.Context, topicID, userID int) (int, bool, error) {
	return changed(tx.q.AddFavorite(ctx, sqlcgen.AddFavoriteParams{TopicID: topicID, UserID: userID}))
}

func (tx *Tx) DeleteTopicFavoriteRow(ctx context.Context, topicID, userID int) (int, bool, error) {
	return changed(tx.q.RemoveFavorite(ctx, sqlcgen.RemoveFavoriteParams{TopicID: topicID, UserID: userID}))
}

func (tx *Tx) InsertTopicUpvote(ctx context.Context, topicID, userID int, note string) (int, time.Time, error) {
	row, err := tx.q.AddUpvote(ctx, sqlcgen.AddUpvoteParams{TopicID: topicID, UserID: userID, Description: note})
	return row.ID, row.CreatedAt, err
}

func (tx *Tx) adjust(ctx context.Context, table, column string, id, delta int) error {
	_, err := tx.conn.Exec(ctx, `UPDATE `+table+` SET `+column+` = GREATEST(`+column+` + $1, 0) WHERE id = $2`, delta, id)
	return err
}

func (tx *Tx) AdjustTopicCount(ctx context.Context, topicID int, column string, delta int) error {
	return tx.adjust(ctx, `topic`, column, topicID, delta)
}

func (tx *Tx) AdjustReplyCount(ctx context.Context, replyID int, column string, delta int) error {
	return tx.adjust(ctx, `topic_reply`, column, replyID, delta)
}

func (tx *Tx) LockMoemoepoint(ctx context.Context, userID int) (int, error) {
	balance, err := tx.q.LockBalance(ctx, userID)
	if database.NoRows(err) {
		return 0, ErrNotFound
	}
	return balance, err
}

func (tx *Tx) SetBestAnswerID(ctx context.Context, topicID int, replyID *int, bump bool, now, cutoff time.Time) error {
	if replyID == nil || !bump {
		return tx.q.SetBestAnswer(ctx, sqlcgen.SetBestAnswerParams{ReplyID: replyID, ID: topicID})
	}
	return tx.q.SetBestAnswerAndBump(ctx, sqlcgen.SetBestAnswerAndBumpParams{ReplyID: replyID, Cutoff: cutoff, At: now, ID: topicID})
}

func (tx *Tx) SetPinnedReplyID(ctx context.Context, topicID int, replyID *int) error {
	return tx.q.SetPinnedReply(ctx, sqlcgen.SetPinnedReplyParams{ReplyID: replyID, ID: topicID})
}

func (tx *Tx) FindHiddenTopicRow(ctx context.Context, topicID int, lock bool) (*HiddenTopicRow, error) {
	if lock {
		row, err := tx.q.LockHiddenTopic(ctx, topicID)
		return one(HiddenTopicRow(row), err)
	}
	return one(tx.q.GetHiddenTopic(ctx, topicID))
}

type TopicPurgeCounts = sqlcgen.CountDependentsRow

func (tx *Tx) CountTopicDependents(ctx context.Context, topicID int) (TopicPurgeCounts, error) {
	return tx.q.CountDependents(ctx, topicID)
}

type LotteryEscrowRow = sqlcgen.LockLotteriesRow

func (tx *Tx) LockTopicLotteries(ctx context.Context, topicID int) ([]LotteryEscrowRow, error) {
	return tx.q.LockLotteries(ctx, topicID)
}

func (tx *Tx) SumOpenEscrow(ctx context.Context, topicID int) (int, error) {
	return tx.q.SumOpenEscrow(ctx, topicID)
}

func (tx *Tx) PurgeTopic(ctx context.Context, topicID int) error {
	if err := tx.q.DeleteViewDays(ctx, int64(topicID)); err != nil {
		return err
	}
	if err := tx.q.DeleteTopicNotices(ctx, fmt.Sprintf("/topic/%d", topicID)); err != nil {
		return err
	}
	return tx.q.DeleteTopic(ctx, topicID)
}

func (tx *Tx) CountReplyComments(ctx context.Context, replyID int) (int, error) {
	return tx.q.CountReplyComments(ctx, replyID)
}

func (tx *Tx) TopicAuthor(ctx context.Context, topicID int) (int, error) {
	return tx.q.GetTopicAuthor(ctx, topicID)
}

// TopicSection is the name of the section the topic is filed under, or "".
func (tx *Tx) TopicSection(ctx context.Context, topicID int) (string, error) {
	names, err := tx.q.GetTopicSection(ctx, topicID)
	if err != nil || len(names) == 0 {
		return "", err
	}
	return names[0], nil
}

func (tx *Tx) SetTopicCategory(ctx context.Context, topicID int, category string) error {
	return tx.q.SetTopicCategory(ctx, sqlcgen.SetTopicCategoryParams{Category: category, ID: topicID})
}

func (tx *Tx) SectionLabels(ctx context.Context) (map[string]string, error) {
	rows, err := tx.q.ListSectionLabels(ctx)
	labels := make(map[string]string, len(rows))
	for _, row := range rows {
		labels[row.Name] = row.Label
	}
	return labels, err
}

func (tx *Tx) HasTopicTitled(ctx context.Context, userID int, title string) (bool, error) {
	return tx.q.HasTopicTitled(ctx, sqlcgen.HasTopicTitledParams{UserID: userID, Title: title})
}
