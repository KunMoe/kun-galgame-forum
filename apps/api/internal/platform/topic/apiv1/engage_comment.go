package apiv1

import (
	"context"
	"strconv"

	msgModel "kun-galgame-api/internal/platform/message/model"
	msgService "kun-galgame-api/internal/platform/message/service"
	"kun-galgame-api/internal/platform/moemoepoint"
	"kun-galgame-api/internal/platform/topic/repository"
	"kun-galgame-api/pkg/problem"
)

func (x *Interactions) likeComment(ctx context.Context, in *commentInput) (*commentOutput, error) {
	if p := x.ready(); p != nil {
		return nil, p
	}
	topic, _, comment, user, p := x.reads.visibleComment(ctx, in.CommentID)
	if p != nil {
		return nil, p
	}
	if !capsForComment(topic, comment.UserID, user).Like {
		return nil, selfLikeForbidden()
	}
	var jobs []pendingAward
	err := x.reads.Topics.InTx(ctx, func(tx *repository.Tx) error {
		jobs = jobs[:0]
		id, inserted, err := tx.InsertCommentLike(ctx, comment.ID, user.ID)
		if err != nil || !inserted {
			return err
		}
		jobs = append(jobs, pendingAward{
			userID: comment.UserID,
			delta:  1,
			reason: moemoepoint.ReasonLiked,
			ref:    moemoepoint.Ref("topic_comment", comment.ID),
			key:    moemoepoint.Key("liked", "topic_comment_like_"+strconv.Itoa(id)),
		})
		preview := truncateRunes(comment.Content, moemoepoint.TextPreviewLength)
		return dedupMessage(ctx, tx, user.ID, comment.UserID, "liked", preview,
			msgService.BuildTopicLink(comment.TopicID, 0, comment.ID), msgModel.TopicCommentRef(comment.ID, comment.TopicID))
	})
	if err := x.afterCommit(err, jobs); err != nil {
		return nil, problem.From(err)
	}
	return x.reads.commentOut(ctx, topic, comment.ID, user)
}

func (x *Interactions) unlikeComment(ctx context.Context, in *commentInput) (*commentOutput, error) {
	if p := x.ready(); p != nil {
		return nil, p
	}
	topic, _, comment, user, p := x.reads.visibleComment(ctx, in.CommentID)
	if p != nil {
		return nil, p
	}
	var jobs []pendingAward
	err := x.reads.Topics.InTx(ctx, func(tx *repository.Tx) error {
		jobs = jobs[:0]
		id, deleted, err := tx.DeleteCommentLikeRow(ctx, comment.ID, user.ID)
		if err != nil || !deleted {
			return err
		}
		jobs = append(jobs, pendingAward{
			userID: comment.UserID,
			delta:  -1,
			reason: moemoepoint.ReasonLiked,
			ref:    moemoepoint.Ref("topic_comment", comment.ID),
			key:    moemoepoint.Key("unliked", "topic_comment_like_"+strconv.Itoa(id)),
		})
		return nil
	})
	if err := x.afterCommit(err, jobs); err != nil {
		return nil, problem.From(err)
	}
	return x.reads.commentOut(ctx, topic, comment.ID, user)
}
