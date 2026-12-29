package repository

import (
	"context"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	topicRepo "kun-galgame-api/internal/platform/topic/repository"
)

type UserListQuery struct {
	OwnerID       int
	Relation      string
	IncludeNSFW   bool
	Authenticated bool
	Offset        int
	Limit         int
}

type UserTopicRow struct {
	ID      int
	Title   string
	Created time.Time
}

type UserReplyRow struct {
	ID          int
	UserID      int
	TopicID     int
	TopicTitle  string
	TopicUserID int
	Floor       int
	Content     string
	Created     time.Time
}

type UserCommentRow struct {
	ID          int
	UserID      int
	TopicID     int
	TopicTitle  string
	TopicUserID int
	Content     string
	Created     time.Time
}

func (r *UserContentRepository) ListUserTopics(ctx context.Context, q UserListQuery) ([]UserTopicRow, int, error) {
	s := listSpec{from: `topic`, columns: `topic.id, topic.title, topic.created`, order: `topic.created DESC, topic.id DESC`}
	switch q.Relation {
	case "authored":
		s.where.And(`topic.user_id = ?`, q.OwnerID)
		sharedVisibleTopic(&s.where, q.Authenticated)
	case "liked":
		s.from += ` JOIN topic_reaction ON topic_reaction.topic_id = topic.id AND topic_reaction.reaction = 'like'`
		s.where.And(`topic_reaction.user_id = ?`, q.OwnerID)
		sharedVisibleTopic(&s.where, q.Authenticated)
	case "upvoted":
		s.from += ` JOIN topic_upvote ON topic_upvote.topic_id = topic.id`
		s.where.And(`topic_upvote.user_id = ?`, q.OwnerID)
		sharedVisibleTopic(&s.where, q.Authenticated)
	case "favorited":
		s.from += ` JOIN topic_favorite ON topic_favorite.topic_id = topic.id`
		s.where.And(`topic_favorite.user_id = ?`, q.OwnerID)
		sharedVisibleTopic(&s.where, q.Authenticated)
	case "hidden":
		s.where.And(`topic.user_id = ? AND topic.status = 1`, q.OwnerID)
	default:
		return []UserTopicRow{}, 0, nil
	}
	safeTopic(&s.where, q.IncludeNSFW)
	return pageOf[UserTopicRow](ctx, r.db, s, q.Offset, q.Limit)
}

func (r *UserContentRepository) ListUserReplies(ctx context.Context, q UserListQuery) ([]UserReplyRow, int, error) {
	s := listSpec{
		from: `topic_reply JOIN topic ON topic.id = topic_reply.topic_id`,
		columns: `topic_reply.id, topic_reply.user_id, topic_reply.topic_id, topic.title AS topic_title, topic.user_id AS topic_user_id,
			topic_reply.floor, COALESCE(topic_reply.content, '') AS content, topic_reply.created`,
		order: `topic_reply.created DESC, topic_reply.id DESC`,
	}
	s.where.And(`topic_reply.status = 0`)
	sharedVisibleTopic(&s.where, q.Authenticated)
	switch q.Relation {
	case "authored":
		s.where.And(`topic_reply.user_id = ?`, q.OwnerID)
	case "received":
		s.where.And(`topic.user_id = ?`, q.OwnerID)
	case "liked":
		s.from += ` JOIN topic_reply_reaction ON topic_reply_reaction.topic_reply_id = topic_reply.id AND topic_reply_reaction.reaction = 'like'`
		s.where.And(`topic_reply_reaction.user_id = ?`, q.OwnerID)
	default:
		return []UserReplyRow{}, 0, nil
	}
	safeTopic(&s.where, q.IncludeNSFW)
	return pageOf[UserReplyRow](ctx, r.db, s, q.Offset, q.Limit)
}

func (r *UserContentRepository) ListUserComments(ctx context.Context, q UserListQuery) ([]UserCommentRow, int, error) {
	s := listSpec{
		from: `topic_comment JOIN topic ON topic.id = topic_comment.topic_id`,
		columns: `topic_comment.id, topic_comment.user_id, topic_comment.topic_id, topic.title AS topic_title, topic.user_id AS topic_user_id,
			topic_comment.content, topic_comment.created`,
		order: `topic_comment.created DESC, topic_comment.id DESC`,
	}
	s.where.And(`topic_comment.status = 0`)
	sharedVisibleTopic(&s.where, q.Authenticated)
	switch q.Relation {
	case "authored":
		s.where.And(`topic_comment.user_id = ?`, q.OwnerID)
	case "received":
		s.where.And(`topic_comment.target_user_id = ?`, q.OwnerID)
	case "liked":
		s.from += ` JOIN topic_comment_like ON topic_comment_like.topic_comment_id = topic_comment.id`
		s.where.And(`topic_comment_like.user_id = ?`, q.OwnerID)
	default:
		return []UserCommentRow{}, 0, nil
	}
	safeTopic(&s.where, q.IncludeNSFW)
	return pageOf[UserCommentRow](ctx, r.db, s, q.Offset, q.Limit)
}

// sharedVisibleTopic is what a list anyone may open can show of a topic. Hidden
// titles used to leak through every profile list but the hidden one, and
// view_restricted must not widen a shared list.
func sharedVisibleTopic(w *database.Where, authenticated bool) {
	w.And(`topic.status != 1`)
	w.And(topicRepo.SharedListPredicate("topic", authenticated))
}

func safeTopic(w *database.Where, includeNSFW bool) {
	if !includeNSFW {
		w.And(`topic.is_nsfw = false`)
	}
}
