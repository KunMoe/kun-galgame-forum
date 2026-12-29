package notify

import (
	"context"
	"fmt"
	"strings"

	"kun-galgame-api/internal/infrastructure/database"
	msgModel "kun-galgame-api/internal/platform/message/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Kind string

const (
	Upvoted   Kind = "upvoted"
	Liked     Kind = "liked"
	Favorite  Kind = "favorite"
	Replied   Kind = "replied"
	Commented Kind = "commented"
	Followed  Kind = "followed"
	Solution  Kind = "solution"
	PinReply  Kind = "pin-reply"
	Mentioned Kind = "mentioned"
	Admin     Kind = "admin"
	Expired   Kind = "expired"
	Requested Kind = "requested"
	Merged    Kind = "merged"
	Declined  Kind = "declined"

	LotteryWon      Kind = "lottery-won"
	LotteryClosed   Kind = "lottery-closed"
	LotteryExpired  Kind = "lottery-expired"
	LotteryReturned Kind = "lottery-returned"
	PollClosed      Kind = "poll-closed"
	PollOptionGone  Kind = "poll-option-removed"

	UserFollowed     Kind = "user-followed"
	FolloweeTopic    Kind = "followee-topic"
	FolloweeActivity Kind = "followee-activity"
	SubscribedTopic  Kind = "subscribed-topic"

	ResourceRelocated Kind = "resource-relocated"
	ResourceRemoved   Kind = "resource-removed"
	SystemNotice      Kind = "notice"
)

const notifyContentLimit = 233

type Spec struct {
	SenderID   int
	ReceiverID int
	Kind       Kind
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
	pool *pgxpool.Pool
}

func NewNotifier(pool *pgxpool.Pool) Notifier {
	return &notifier{pool: pool}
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
		tx = n.pool
	}

	return SendOnce(ctx, tx, &msgModel.Message{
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
