package service

import (
	"context"
	"errors"

	"kun-galgame-api/internal/platform/topic/repository"
)

// Removals deletes what a moderator took down. The author is not charged for it
// and a target that is already gone is not an error.
type Removals struct {
	topics   *repository.TopicRepository
	replies  *repository.ReplyRepository
	comments *repository.CommentRepository
}

func NewRemovals(topics *repository.TopicRepository, replies *repository.ReplyRepository, comments *repository.CommentRepository) *Removals {
	return &Removals{topics: topics, replies: replies, comments: comments}
}

func (r *Removals) Reply(ctx context.Context, replyID int) error {
	reply, err := r.replies.FindByID(ctx, replyID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return r.topics.InTx(ctx, func(tx *repository.Tx) error {
		if err := tx.DeleteRepliesByIDs(ctx, []int{replyID}); err != nil {
			return err
		}
		return tx.RecomputeTopicCounts(ctx, reply.TopicID)
	})
}

func (r *Removals) Comment(ctx context.Context, commentID int) error {
	comment, err := r.comments.FindCommentByID(ctx, commentID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return r.topics.InTx(ctx, func(tx *repository.Tx) error {
		if err := tx.DeleteCommentLikes(ctx, commentID); err != nil {
			return err
		}
		if err := tx.DeleteComment(ctx, commentID); err != nil {
			return err
		}
		return tx.RecomputeTopicCounts(ctx, comment.TopicID)
	})
}
