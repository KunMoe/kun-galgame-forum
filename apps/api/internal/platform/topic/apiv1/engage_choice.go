package apiv1

import (
	"context"
	"errors"
	"strconv"
	"time"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	msgModel "kun-galgame-api/internal/platform/message/model"
	"kun-galgame-api/internal/platform/moemoepoint"
	"kun-galgame-api/internal/platform/topic/model"
	"kun-galgame-api/internal/platform/topic/repository"
	"kun-galgame-api/pkg/problem"
	"kun-galgame-api/pkg/userclient"
)

func sameID(p *int, id int) bool {
	return p != nil && *p == id
}

func (x *Interactions) choiceReply(ctx context.Context, topicID int, raw repr.DecimalID) (*model.TopicReply, error) {
	id, ok := repr.ParsePathID(string(raw))
	if !ok {
		return nil, unknownReply()
	}
	row, err := x.reads.replies.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, unknownReply()
		}
		return nil, problem.Internal(err)
	}
	if row.TopicID != topicID || row.Status != 0 {
		return nil, unknownReply()
	}
	users, p := x.reads.LookupUsers(ctx, []int{row.UserID})
	if p != nil {
		return nil, p
	}
	u, ok := users[row.UserID]
	if !ok || !userclient.IsRenderable(u) {
		return nil, unknownReply()
	}
	return row, nil
}

func (x *Interactions) setBestAnswer(ctx context.Context, in *setTopicReplyInput) (*topicOutput, error) {
	topic, user, p := x.visiblePublishedTopic(ctx, in.TopicID)
	if p != nil {
		return nil, p
	}
	if !capsForTopic(topic, user).SetBestAnswer {
		return nil, httpapi.PermissionRequired()
	}
	reply, err := x.choiceReply(ctx, topic.ID, in.Body.ReplyID)
	if err != nil {
		return nil, err
	}
	if sameID(topic.BestAnswerID, reply.ID) {
		return x.topicOut(ctx, topic.ID, user)
	}
	var prev *model.TopicReply
	if topic.BestAnswerID != nil {
		row, findErr := x.reads.replies.FindByID(ctx, *topic.BestAnswerID)
		if findErr != nil && !errors.Is(findErr, repository.ErrNotFound) {
			return nil, problem.Internal(findErr)
		}
		if findErr == nil {
			prev = row
		}
	}
	var jobs []pendingAward
	err = x.reads.Topics.InTx(ctx, func(tx *repository.Tx) error {
		jobs = jobs[:0]
		id := reply.ID
		if err := tx.SetBestAnswerID(ctx, topic.ID, &id, true, time.Now(), x.reads.BumpCutoff()); err != nil {
			return err
		}
		if reply.UserID != topic.UserID {
			jobs = append(jobs, pendingAward{
				userID: reply.UserID,
				delta:  moemoepoint.RewardBestAnswer,
				reason: moemoepoint.ReasonContentApproved,
				ref:    moemoepoint.Ref("topic_reply", reply.ID),
				key:    moemoepoint.KeyNonce("best_answer_set", "topic_reply_"+strconv.Itoa(reply.ID)),
			})
			if err := x.emitSolution(ctx, tx, user.ID, reply.UserID, replyPlainPreview(*reply), reply); err != nil {
				return err
			}
		}
		if prev != nil && prev.UserID != topic.UserID {
			jobs = append(jobs, pendingAward{
				userID: prev.UserID,
				delta:  -moemoepoint.RewardBestAnswer,
				reason: moemoepoint.ReasonContentRemoved,
				ref:    moemoepoint.Ref("topic_reply", prev.ID),
				key:    moemoepoint.KeyNonce("best_answer_cleared", "topic_reply_"+strconv.Itoa(prev.ID)),
			})
		}
		return nil
	})
	if err := x.afterCommit(err, jobs); err != nil {
		return nil, problem.From(err)
	}
	return x.topicOut(ctx, topic.ID, user)
}

func (x *Interactions) clearBestAnswer(ctx context.Context, in *clearTopicReplyInput) (*topicOutput, error) {
	topic, user, p := x.visiblePublishedTopic(ctx, in.TopicID)
	if p != nil {
		return nil, p
	}
	if !capsForTopic(topic, user).SetBestAnswer {
		return nil, httpapi.PermissionRequired()
	}
	if topic.BestAnswerID == nil {
		return x.topicOut(ctx, topic.ID, user)
	}
	prev, findErr := x.reads.replies.FindByID(ctx, *topic.BestAnswerID)
	if findErr != nil && !errors.Is(findErr, repository.ErrNotFound) {
		return nil, problem.Internal(findErr)
	}
	var jobs []pendingAward
	err := x.reads.Topics.InTx(ctx, func(tx *repository.Tx) error {
		jobs = jobs[:0]
		if err := tx.SetBestAnswerID(ctx, topic.ID, nil, false, time.Time{}, time.Time{}); err != nil {
			return err
		}
		if prev != nil && prev.UserID != topic.UserID {
			jobs = append(jobs, pendingAward{
				userID: prev.UserID,
				delta:  -moemoepoint.RewardBestAnswer,
				reason: moemoepoint.ReasonContentRemoved,
				ref:    moemoepoint.Ref("topic_reply", prev.ID),
				key:    moemoepoint.KeyNonce("best_answer_cleared", "topic_reply_"+strconv.Itoa(prev.ID)),
			})
		}
		return nil
	})
	if err := x.afterCommit(err, jobs); err != nil {
		return nil, problem.From(err)
	}
	return x.topicOut(ctx, topic.ID, user)
}

func (x *Interactions) pinReply(ctx context.Context, in *setTopicReplyInput) (*topicOutput, error) {
	topic, user, p := x.visiblePublishedTopic(ctx, in.TopicID)
	if p != nil {
		return nil, p
	}
	if !capsForTopic(topic, user).PinReply {
		return nil, httpapi.PermissionRequired()
	}
	reply, err := x.choiceReply(ctx, topic.ID, in.Body.ReplyID)
	if err != nil {
		return nil, err
	}
	if sameID(topic.PinnedReplyID, reply.ID) {
		return x.topicOut(ctx, topic.ID, user)
	}
	err = x.reads.Topics.InTx(ctx, func(tx *repository.Tx) error {
		id := reply.ID
		if err := tx.SetPinnedReplyID(ctx, topic.ID, &id); err != nil {
			return err
		}
		if user.ID == reply.UserID {
			return nil
		}
		return notifyTopicLink(ctx, tx, user.ID, reply.UserID, "pin-reply", replyPlainPreview(*reply), topic.ID, reply.Floor, msgModel.ReplyRef(reply.ID, topic.ID))
	})
	if err != nil {
		return nil, problem.From(err)
	}
	return x.topicOut(ctx, topic.ID, user)
}

func (x *Interactions) unpinReply(ctx context.Context, in *clearTopicReplyInput) (*topicOutput, error) {
	topic, user, p := x.visiblePublishedTopic(ctx, in.TopicID)
	if p != nil {
		return nil, p
	}
	if !capsForTopic(topic, user).PinReply {
		return nil, httpapi.PermissionRequired()
	}
	if topic.PinnedReplyID == nil {
		return x.topicOut(ctx, topic.ID, user)
	}
	if err := repository.On(x.reads.Topics.Pool()).SetPinnedReplyID(ctx, topic.ID, nil); err != nil {
		return nil, problem.Internal(err)
	}
	return x.topicOut(ctx, topic.ID, user)
}
