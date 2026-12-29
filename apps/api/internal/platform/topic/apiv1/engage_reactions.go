package apiv1

import (
	"context"
	"strconv"

	msgModel "kun-galgame-api/internal/platform/message/model"
	"kun-galgame-api/internal/platform/moemoepoint"
	"kun-galgame-api/internal/platform/topic/model"
	"kun-galgame-api/internal/platform/topic/repository"
	"kun-galgame-api/pkg/problem"
)

func (x *Interactions) setTopicReaction(ctx context.Context, in *topicReactionInput) (*topicEngagementOutput, error) {
	topic, user, p := x.visiblePublishedTopic(ctx, in.TopicID)
	if p != nil {
		return nil, p
	}
	tok := string(in.Reaction)
	if tok == "like" && user.ID == topic.UserID {
		return nil, selfLikeForbidden()
	}
	var jobs []pendingAward
	err := x.reads.Topics.InTx(ctx, func(tx *repository.Tx) error {
		jobs = jobs[:0]
		return x.applyTopicReactionSet(ctx, tx, topic, user.ID, tok, &jobs)
	})
	if err := x.afterCommit(err, jobs); err != nil {
		return nil, problem.From(err)
	}
	return x.topicEngagementOut(ctx, topic.ID, user)
}

func (x *Interactions) removeTopicReaction(ctx context.Context, in *topicReactionInput) (*topicEngagementOutput, error) {
	topic, user, p := x.visiblePublishedTopic(ctx, in.TopicID)
	if p != nil {
		return nil, p
	}
	var jobs []pendingAward
	err := x.reads.Topics.InTx(ctx, func(tx *repository.Tx) error {
		jobs = jobs[:0]
		return x.applyTopicReactionRemove(ctx, tx, topic, user.ID, string(in.Reaction), &jobs)
	})
	if err := x.afterCommit(err, jobs); err != nil {
		return nil, problem.From(err)
	}
	return x.topicEngagementOut(ctx, topic.ID, user)
}

func (x *Interactions) applyTopicReactionSet(ctx context.Context, tx *repository.Tx, topic *model.Topic, userID int, tok string, jobs *[]pendingAward) error {
	switch tok {
	case "like":
		if err := x.applyTopicReactionRemove(ctx, tx, topic, userID, "dislike", jobs); err != nil {
			return err
		}
	case "dislike":
		if err := x.applyTopicReactionRemove(ctx, tx, topic, userID, "like", jobs); err != nil {
			return err
		}
	}
	id, inserted, err := tx.InsertTopicReaction(ctx, topic.ID, userID, tok)
	if err != nil || !inserted {
		return err
	}
	switch tok {
	case "like":
		if err := tx.AdjustTopicCount(ctx, topic.ID, "like_count", 1); err != nil {
			return err
		}
		*jobs = append(*jobs, pendingAward{
			userID: topic.UserID,
			delta:  1,
			reason: moemoepoint.ReasonLiked,
			ref:    moemoepoint.Ref("topic", topic.ID),
			key:    moemoepoint.Key("liked", "topic_reaction_"+strconv.Itoa(id)),
		})
		return notifyTopicLink(ctx, tx, userID, topic.UserID, "liked", topicPreview(topic.Title), topic.ID, 0, msgModel.TopicRef(topic.ID))
	case "dislike":
		return tx.AdjustTopicCount(ctx, topic.ID, "dislike_count", 1)
	}
	return nil
}

func (x *Interactions) applyTopicReactionRemove(ctx context.Context, tx *repository.Tx, topic *model.Topic, userID int, tok string, jobs *[]pendingAward) error {
	id, deleted, err := tx.DeleteTopicReaction(ctx, topic.ID, userID, tok)
	if err != nil || !deleted {
		return err
	}
	switch tok {
	case "like":
		if err := tx.AdjustTopicCount(ctx, topic.ID, "like_count", -1); err != nil {
			return err
		}
		*jobs = append(*jobs, pendingAward{
			userID: topic.UserID,
			delta:  -1,
			reason: moemoepoint.ReasonLiked,
			ref:    moemoepoint.Ref("topic", topic.ID),
			key:    moemoepoint.Key("unliked", "topic_reaction_"+strconv.Itoa(id)),
		})
	case "dislike":
		return tx.AdjustTopicCount(ctx, topic.ID, "dislike_count", -1)
	}
	return nil
}

func (x *Interactions) setReplyReaction(ctx context.Context, in *replyReactionInput) (*replyEngagementOutput, error) {
	topic, reply, user, p := x.visiblePublishedReply(ctx, in.ReplyID)
	if p != nil {
		return nil, p
	}
	tok := string(in.Reaction)
	if tok == "like" && user.ID == reply.UserID {
		return nil, selfLikeForbidden()
	}
	var jobs []pendingAward
	err := x.reads.Topics.InTx(ctx, func(tx *repository.Tx) error {
		jobs = jobs[:0]
		return x.applyReplyReactionSet(ctx, tx, topic, reply, user.ID, tok, &jobs)
	})
	if err := x.afterCommit(err, jobs); err != nil {
		return nil, problem.From(err)
	}
	return x.replyEngagementOut(ctx, topic, reply.ID, user)
}

func (x *Interactions) removeReplyReaction(ctx context.Context, in *replyReactionInput) (*replyEngagementOutput, error) {
	topic, reply, user, p := x.visiblePublishedReply(ctx, in.ReplyID)
	if p != nil {
		return nil, p
	}
	var jobs []pendingAward
	err := x.reads.Topics.InTx(ctx, func(tx *repository.Tx) error {
		jobs = jobs[:0]
		return x.applyReplyReactionRemove(ctx, tx, reply, user.ID, string(in.Reaction), &jobs)
	})
	if err := x.afterCommit(err, jobs); err != nil {
		return nil, problem.From(err)
	}
	return x.replyEngagementOut(ctx, topic, reply.ID, user)
}

func (x *Interactions) applyReplyReactionSet(ctx context.Context, tx *repository.Tx, topic *model.Topic, reply *model.TopicReply, userID int, tok string, jobs *[]pendingAward) error {
	switch tok {
	case "like":
		if err := x.applyReplyReactionRemove(ctx, tx, reply, userID, "dislike", jobs); err != nil {
			return err
		}
	case "dislike":
		if err := x.applyReplyReactionRemove(ctx, tx, reply, userID, "like", jobs); err != nil {
			return err
		}
	}
	id, inserted, err := tx.InsertReplyReaction(ctx, reply.ID, userID, tok)
	if err != nil || !inserted {
		return err
	}
	switch tok {
	case "like":
		if err := tx.AdjustReplyCount(ctx, reply.ID, "like_count", 1); err != nil {
			return err
		}
		*jobs = append(*jobs, pendingAward{
			userID: reply.UserID,
			delta:  1,
			reason: moemoepoint.ReasonLiked,
			ref:    moemoepoint.Ref("topic_reply", reply.ID),
			key:    moemoepoint.Key("liked", "topic_reply_reaction_"+strconv.Itoa(id)),
		})
		return notifyTopicLink(ctx, tx, userID, reply.UserID, "liked", replyContentPreview(reply.Content), topic.ID, reply.Floor, msgModel.ReplyRef(reply.ID, topic.ID))
	case "dislike":
		return tx.AdjustReplyCount(ctx, reply.ID, "dislike_count", 1)
	}
	return nil
}

func (x *Interactions) applyReplyReactionRemove(ctx context.Context, tx *repository.Tx, reply *model.TopicReply, userID int, tok string, jobs *[]pendingAward) error {
	id, deleted, err := tx.DeleteReplyReaction(ctx, reply.ID, userID, tok)
	if err != nil || !deleted {
		return err
	}
	switch tok {
	case "like":
		if err := tx.AdjustReplyCount(ctx, reply.ID, "like_count", -1); err != nil {
			return err
		}
		*jobs = append(*jobs, pendingAward{
			userID: reply.UserID,
			delta:  -1,
			reason: moemoepoint.ReasonLiked,
			ref:    moemoepoint.Ref("topic_reply", reply.ID),
			key:    moemoepoint.Key("unliked", "topic_reply_reaction_"+strconv.Itoa(id)),
		})
	case "dislike":
		return tx.AdjustReplyCount(ctx, reply.ID, "dislike_count", -1)
	}
	return nil
}
