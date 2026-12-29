package service

import (
	"context"
	"fmt"
	"strings"

	"kun-galgame-api/internal/infrastructure/database"
	msgModel "kun-galgame-api/internal/platform/message/model"
	msgRepo "kun-galgame-api/internal/platform/message/repository"
)

type NotifyKind string

const (
	NotifyUpvoted   NotifyKind = "upvoted"
	NotifyLiked     NotifyKind = "liked"
	NotifyFavorite  NotifyKind = "favorite"
	NotifyReplied   NotifyKind = "replied"
	NotifyCommented NotifyKind = "commented"
	NotifyFollowed  NotifyKind = "followed"
	NotifySolution  NotifyKind = "solution"
	NotifyPinReply  NotifyKind = "pin-reply"
	NotifyMentioned NotifyKind = "mentioned"
	NotifyAdmin     NotifyKind = "admin"
	NotifyExpired   NotifyKind = "expired"
	NotifyRequested NotifyKind = "requested"
	NotifyMerged    NotifyKind = "merged"
	NotifyDeclined  NotifyKind = "declined"

	NotifyLotteryWon      NotifyKind = "lottery-won"
	NotifyLotteryClosed   NotifyKind = "lottery-closed"
	NotifyLotteryExpired  NotifyKind = "lottery-expired"
	NotifyLotteryReturned NotifyKind = "lottery-returned"
	NotifyPollClosed      NotifyKind = "poll-closed"
	NotifyPollOptionGone  NotifyKind = "poll-option-removed"

	NotifyUserFollowed     NotifyKind = "user-followed"
	NotifyFolloweeTopic    NotifyKind = "followee-topic"
	NotifyFolloweeActivity NotifyKind = "followee-activity"
	NotifySubscribedTopic  NotifyKind = "subscribed-topic"

	NotifyResourceRelocated NotifyKind = "resource-relocated"
	NotifyResourceRemoved   NotifyKind = "resource-removed"
	NotifySystemNotice      NotifyKind = "notice"
)

const notifyContentLimit = 233

type Spec struct {
	SenderID   int
	ReceiverID int
	Kind       NotifyKind
	Content    string

	TopicID    int
	ReplyFloor int
	CommentID  int
	WorkID     int
	ToolsetID  int
	WebsiteURL string

	Ref msgModel.Ref
}

type Notifier interface {
	Emit(ctx context.Context, tx database.Conn, spec Spec) error
	EmitMany(ctx context.Context, tx database.Conn, specs []Spec) error
}

type notifier struct {
	repo *msgRepo.MessageRepository
}

func NewNotifier(repo *msgRepo.MessageRepository) Notifier {
	return &notifier{repo: repo}
}

func (n *notifier) Emit(ctx context.Context, tx database.Conn, spec Spec) error {
	if spec.ReceiverID == 0 || spec.SenderID == spec.ReceiverID {
		return nil
	}
	link := buildNotifyLink(spec)
	if link == "" {
		return nil
	}
	content := truncateNotifyContent(spec.Content)

	if tx == nil {
		tx = n.repo.Pool()
	}

	return msgRepo.InsertOnce(ctx, tx, &msgModel.Message{
		SenderID:   spec.SenderID,
		ReceiverID: spec.ReceiverID,
		Type:       string(spec.Kind),
		Content:    content,
		Link:       link,
		Ref:        spec.Ref,
	})
}

func (n *notifier) EmitMany(ctx context.Context, tx database.Conn, specs []Spec) error {
	for _, s := range specs {
		if err := n.Emit(ctx, tx, s); err != nil {
			return err
		}
	}
	return nil
}

func BuildTopicLink(topicID, replyFloor, commentID int) string {
	switch {
	case commentID > 0:
		return fmt.Sprintf("/topic/%d?comment=%d", topicID, commentID)
	case replyFloor > 0:
		return fmt.Sprintf("/topic/%d?reply=%d", topicID, replyFloor)
	default:
		return fmt.Sprintf("/topic/%d", topicID)
	}
}

func buildNotifyLink(spec Spec) string {
	switch {
	case spec.TopicID > 0:
		return BuildTopicLink(spec.TopicID, spec.ReplyFloor, spec.CommentID)
	case spec.WorkID > 0:
		return fmt.Sprintf("/galgame/%d", spec.WorkID)
	case spec.ToolsetID > 0:
		return fmt.Sprintf("/toolset/%d", spec.ToolsetID)
	case spec.WebsiteURL != "":
		return "/website/" + spec.WebsiteURL
	}
	return ""
}

func truncateNotifyContent(s string) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) > notifyContentLimit {
		return string(r[:notifyContentLimit])
	}
	return s
}
