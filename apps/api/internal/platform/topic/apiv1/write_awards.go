package apiv1

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/middleware"
	msgModel "kun-galgame-api/internal/platform/message/model"
	"kun-galgame-api/internal/platform/moemoepoint"
	"kun-galgame-api/internal/platform/topic/model"
	"kun-galgame-api/internal/platform/topic/repository"
	"kun-galgame-api/internal/platform/topic/service"
	"kun-galgame-api/internal/platform/trust/gate"
	"kun-galgame-api/pkg/problem"

	"gorm.io/gorm"
)

type pendingAward struct {
	userID int
	delta  int
	reason string
	ref    string
	key    string
}

func (w *Writes) db() *gorm.DB {
	if w == nil || w.reads == nil || w.reads.Topics == nil {
		return nil
	}
	return w.reads.Topics.DB()
}

func (w *Writes) caller(ctx context.Context) *middleware.UserInfo {
	return httpapi.User(ctx)
}

func (w *Writes) flushAwards(awards []pendingAward) {
	if w.award == nil {
		return
	}
	for _, a := range awards {
		w.award(a.userID, a.delta, a.reason, a.ref, a.key)
	}
}

func (w *Writes) notifyTopicMentions(ctx context.Context, tx *gorm.DB, senderID, topicID int, content string) error {
	return w.notifyMentions(ctx, tx, senderID, topicID, 0, msgModel.TopicRef(topicID), content)
}

func (w *Writes) notifyReplyMentions(ctx context.Context, tx *gorm.DB, senderID int, reply *model.TopicReply, content string) error {
	return w.notifyMentions(ctx, tx, senderID, reply.TopicID, reply.Floor, msgModel.ReplyRef(reply.ID, reply.TopicID), content)
}

func (w *Writes) notifyMentions(ctx context.Context, tx *gorm.DB, senderID, topicID, replyFloor int, ref msgModel.Ref, content string) error {
	muted, err := mutedReaders(tx, topicID, service.MentionedIDs(content, mentionCap))
	if err != nil {
		return err
	}
	var h service.InteractionHelpers
	return h.NotifyMentionsLimited(ctx, tx, senderID, topicID, replyFloor, 0, ref, content, mentionCap, muted)
}

func mutedReaders(tx *gorm.DB, topicID int, userIDs []int) (map[int]bool, error) {
	levels, err := repository.SubscriptionLevels(tx, topicID, userIDs)
	if err != nil {
		return nil, err
	}
	muted := make(map[int]bool, len(levels))
	for id, level := range levels {
		if level == model.SubscriptionMuted {
			muted[id] = true
		}
	}
	return muted, nil
}

func topicCreatedAward(userID, topicID int, consume bool) pendingAward {
	delta := topicSectionFootprint(consume)
	reason := moemoepoint.ReasonContentApproved
	if consume {
		reason = moemoepoint.ReasonContentRemoved
	}
	return pendingAward{
		userID: userID,
		delta:  delta,
		reason: reason,
		ref:    moemoepoint.Ref("topic", topicID),
		key:    moemoepoint.Key("topic_created", fmt.Sprintf("topic_%d", topicID)),
	}
}

func topicCostChangedAward(authorID, topicID, delta int) pendingAward {
	reason := moemoepoint.ReasonContentApproved
	if delta < 0 {
		reason = moemoepoint.ReasonContentRemoved
	}
	return pendingAward{
		userID: authorID,
		delta:  delta,
		reason: reason,
		ref:    moemoepoint.Ref("topic", topicID),
		key:    moemoepoint.KeyNonce("topic_cost_changed", fmt.Sprintf("topic_%d", topicID)),
	}
}

func repliedAward(authorID, replyID int) pendingAward {
	return pendingAward{
		userID: authorID,
		delta:  1,
		reason: moemoepoint.ReasonContentApproved,
		ref:    moemoepoint.Ref("topic_reply", replyID),
		key:    moemoepoint.Key("replied", fmt.Sprintf("topic_reply_%d", replyID)),
	}
}

func replyDeletedAward(authorID, replyID, penalty int) pendingAward {
	return pendingAward{
		userID: authorID,
		delta:  -penalty,
		reason: moemoepoint.ReasonContentRemoved,
		ref:    moemoepoint.Ref("topic_reply", replyID),
		key:    moemoepoint.Key("reply_deleted", fmt.Sprintf("topic_reply_%d", replyID)),
	}
}

func (w *Writes) rejectContent(ctx context.Context, text string, authorID int) (gate.Verdict, *problem.Problem) {
	id := int64(authorID)
	verdict := w.check.Verdict(ctx, text, &id)
	if verdict.Decision == gate.DecisionDeny {
		return verdict, httpapi.ContentRejected()
	}
	return verdict, nil
}

func (w *Writes) scanTopic(verdict gate.Verdict, topicID, authorID int, text string) {
	if verdict.Decision == gate.DecisionHold {
		slog.Info("trust check hold", "subject_kind", gate.SubjectKindTopic, "subject_id", topicID, "author_id", authorID, "matched", verdict.Matched)
	}
	w.scan.ScanBg(gate.SubjectKindTopic, strconv.Itoa(topicID), text, int64(authorID), verdict.Skipped)
}

func (w *Writes) scanReply(verdict gate.Verdict, replyID, authorID int, text string) {
	if verdict.Decision == gate.DecisionHold {
		slog.Info("trust check hold", "subject_kind", gate.SubjectKindReply, "subject_id", replyID, "author_id", authorID, "matched", verdict.Matched)
	}
	w.scan.ScanBg(gate.SubjectKindReply, strconv.Itoa(replyID), text, int64(authorID), verdict.Skipped)
}

func (w *Writes) loadTopic(id int) (*model.Topic, *problem.Problem) {
	topic, err := w.reads.Topics.FindByID(id)
	if err != nil {
		return nil, problem.Internal(err)
	}
	return topic, nil
}

func (w *Writes) loadReply(id int) (*model.TopicReply, *problem.Problem) {
	row, err := w.reads.replies.FindByID(id)
	if err != nil {
		return nil, problem.Internal(err)
	}
	return row, nil
}

type TxFail struct {
	P *problem.Problem
}

func (e TxFail) Error() string {
	if e.P == nil {
		return "tx fail"
	}
	return e.P.Error()
}

func TxProblem(err error) *problem.Problem {
	var f TxFail
	if asTxFail(err, &f) {
		return f.P
	}
	return nil
}

func asTxFail(err error, dest *TxFail) bool {
	if err == nil {
		return false
	}
	f, ok := err.(TxFail)
	if !ok {
		return false
	}
	*dest = f
	return true
}
