package apiv1

import (
	"context"
	"strconv"
	"strings"
	"time"

	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	msgModel "kun-galgame-api/internal/platform/message/model"
	"kun-galgame-api/internal/platform/moemoepoint"
	"kun-galgame-api/internal/platform/topic/repository"
	"kun-galgame-api/pkg/problem"
)

func trimUpvoteNote(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(*p)
}

func notePtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (x *Interactions) upvoteTopic(ctx context.Context, in *upvoteTopicInput) (*upvoteTopicOutput, error) {
	topic, user, p := x.visiblePublishedTopic(ctx, in.TopicID)
	if p != nil {
		return nil, p
	}
	if user.ID == topic.UserID {
		return nil, selfUpvoteForbidden()
	}
	note := trimUpvoteNote(in.Body.Note)
	var (
		jobs    []pendingAward
		rowID   int
		created time.Time
	)
	err := x.reads.Topics.InTx(ctx, func(tx *repository.Tx) error {
		jobs = jobs[:0]
		balance, err := tx.LockMoemoepoint(ctx, user.ID)
		if err != nil {
			return err
		}
		if balance < moemoepoint.CostUpvoteSender {
			p := problem.New(problem.CodeMoemoepointInsufficient, "The caller's moemoepoint balance is below what the operation costs.")
			p.SetExtension("required", moemoepoint.CostUpvoteSender)
			return p
		}
		id, at, err := tx.InsertTopicUpvote(ctx, topic.ID, user.ID, note)
		if err != nil {
			return err
		}
		rowID, created = id, at
		if err := tx.ApplyUpvoteCountAndTime(ctx, topic.ID, time.Now(), x.reads.BumpCutoff()); err != nil {
			return err
		}
		ref := moemoepoint.Ref("topic_upvote", id)
		jobs = append(jobs,
			pendingAward{
				userID: user.ID,
				delta:  -moemoepoint.CostUpvoteSender,
				reason: moemoepoint.ReasonContentRemoved,
				ref:    ref,
				key:    moemoepoint.Key("upvote_sent", "topic_upvote_"+strconv.Itoa(id)),
			},
			pendingAward{
				userID: topic.UserID,
				delta:  moemoepoint.RewardUpvoteOwner,
				reason: moemoepoint.ReasonContentApproved,
				ref:    ref,
				key:    moemoepoint.Key("upvote_received", "topic_upvote_"+strconv.Itoa(id)),
			},
		)
		return notifyTopicLink(ctx, tx, user.ID, topic.UserID, "upvoted", topicPreview(topic.Title), topic.ID, 0, msgModel.TopicRef(topic.ID))
	})
	if err := x.afterCommit(err, jobs); err != nil {
		return nil, problem.From(err)
	}
	users, p := x.reads.LookupUsers(ctx, []int{user.ID})
	if p != nil {
		return nil, p
	}
	upvoter := repr.DeletedUserRef(user.ID)
	if u, ok := users[user.ID]; ok {
		upvoter = repr.NewUserRef(x.reads.Cdn, u)
	}
	return &upvoteTopicOutput{Body: TopicUpvote{
		Object:    "topic_upvote",
		ID:        repr.ID(rowID),
		TopicID:   repr.ID(topic.ID),
		Upvoter:   upvoter,
		Note:      notePtr(note),
		CreatedAt: repr.Timestamp(created),
	}}, nil
}
