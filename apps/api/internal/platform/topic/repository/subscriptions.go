package repository

import (
	"context"
	"errors"
	"slices"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/topic/model"
	"kun-galgame-api/internal/platform/topic/repository/sqlcgen"
)

// FindSubscription returns nil when the reader has no row, which is the
// normal level.
func (tx *Tx) FindSubscription(ctx context.Context, userID, topicID int) (*model.TopicSubscription, error) {
	row, err := tx.q.GetSubscription(ctx, sqlcgen.GetSubscriptionParams{UserID: userID, TopicID: topicID})
	if database.NoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *TopicRepository) FindSubscription(ctx context.Context, userID, topicID int) (*model.TopicSubscription, error) {
	return On(r.pool).FindSubscription(ctx, userID, topicID)
}

func (tx *Tx) SetSubscriptionLevel(ctx context.Context, userID, topicID int, level string) (*model.TopicSubscription, error) {
	switch level {
	case model.SubscriptionNormal:
		return nil, tx.q.Unsubscribe(ctx, sqlcgen.UnsubscribeParams{UserID: userID, TopicID: topicID})
	case model.SubscriptionWatching:
		last, err := tx.q.LastVisibleFloor(ctx, topicID)
		if err != nil {
			return nil, err
		}
		if err := tx.q.Watch(ctx, sqlcgen.WatchParams{UserID: userID, TopicID: topicID, LastReadFloor: last}); err != nil {
			return nil, err
		}
	case model.SubscriptionMuted:
		if err := tx.q.Mute(ctx, sqlcgen.MuteParams{UserID: userID, TopicID: topicID}); err != nil {
			return nil, err
		}
	default:
		return nil, errors.New("unknown subscription level " + level)
	}
	return tx.FindSubscription(ctx, userID, topicID)
}

func (tx *Tx) WatchOwnTopic(ctx context.Context, userID, topicID int) error {
	return tx.q.WatchOwnTopic(ctx, sqlcgen.WatchOwnTopicParams{UserID: userID, TopicID: topicID})
}

// MarkTopicRead moves a watching reader's position forward, never back, and
// closes their open folded notice once they have seen the last visible floor.
func (tx *Tx) MarkTopicRead(ctx context.Context, userID, topicID, floor int) (*model.TopicSubscription, error) {
	last, err := tx.q.LastVisibleFloor(ctx, topicID)
	if err != nil {
		return nil, err
	}
	if err := tx.q.AdvanceReader(ctx, sqlcgen.AdvanceReaderParams{Floor: min(floor, last), UserID: userID, TopicID: topicID}); err != nil {
		return nil, err
	}
	row, err := tx.FindSubscription(ctx, userID, topicID)
	if err != nil || row == nil || row.NotificationLevel != model.SubscriptionWatching {
		return row, err
	}
	if row.NoticeMessageID != nil && row.LastReadFloor >= last {
		if err := tx.q.CloseNotice(ctx, sqlcgen.CloseNoticeParams{ID: *row.NoticeMessageID, ReceiverID: userID}); err != nil {
			return nil, err
		}
	}
	return row, nil
}

func (tx *Tx) SubscriptionLevels(ctx context.Context, topicID int, userIDs []int) (map[int]string, error) {
	out := make(map[int]string, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := tx.q.ListLevels(ctx, sqlcgen.ListLevelsParams{TopicID: topicID, UserIds: userIDs})
	for _, r := range rows {
		out[r.UserID] = r.NotificationLevel
	}
	return out, err
}

type ReplyFanOut struct {
	TopicID    int
	Floor      int
	ReplyID    int
	ReplierID  int
	Preview    string
	Link       string
	NoticeType string
	// Exclude holds the readers this reply already notifies another way: the
	// author's replied message and the mentioned users' mentioned message.
	Exclude []int
	// Notify is false for a topic the fan-out cannot judge visibility of.
	Notify bool
}

func (tx *Tx) FanOutReply(ctx context.Context, in ReplyFanOut) error {
	if err := tx.q.AdvanceReader(ctx, sqlcgen.AdvanceReaderParams{Floor: in.Floor, UserID: in.ReplierID, TopicID: in.TopicID}); err != nil {
		return err
	}
	if err := tx.q.MarkTopicActive(ctx, in.TopicID); err != nil {
		return err
	}
	if !in.Notify {
		return nil
	}
	recipients, err := tx.q.ListWatchers(ctx, sqlcgen.ListWatchersParams{
		TopicID: in.TopicID, Exclude: append([]int{in.ReplierID}, in.Exclude...),
	})
	if err != nil || len(recipients) == 0 {
		return err
	}
	replyID := int64(in.ReplyID)
	continued, err := tx.q.ContinueNotices(ctx, sqlcgen.ContinueNoticesParams{
		SenderID: in.ReplierID, Content: in.Preview, ReplyID: &replyID, Floor: in.Floor,
		TopicID: in.TopicID, Recipients: recipients, Type: in.NoticeType,
	})
	if err != nil {
		return err
	}
	fresh := slices.DeleteFunc(recipients, func(id int) bool { return slices.Contains(continued, id) })
	if len(fresh) == 0 {
		return nil
	}
	return tx.q.OpenNotices(ctx, sqlcgen.OpenNoticesParams{
		SenderID: in.ReplierID, Type: in.NoticeType, Content: in.Preview, Link: in.Link,
		ReplyID: replyID, TopicID: in.TopicID, Recipients: fresh, Floor: &in.Floor,
	})
}

type SubscribedTopicRow struct {
	model.TopicKeysetRow
	AccessScope      string
	HiddenBy         string
	LastReadFloor    int
	ActivityAt       time.Time
	UnreadCount      int
	FirstUnreadFloor *int
}

type SubscribedPos struct {
	ActivityAt time.Time
	TopicID    int
}

type SubscribedQuery struct {
	UserID      int
	HasUnread   bool
	IncludeNSFW bool
	Limit       int
	Pos         *SubscribedPos
}

const unreadReplies = `FROM topic_reply r WHERE r.topic_id = s.topic_id AND r.status = 0
	AND r.floor > s.last_read_floor AND r.user_id <> s.user_id`

func (r *TopicRepository) ListSubscribed(ctx context.Context, q SubscribedQuery) ([]SubscribedTopicRow, error) {
	var w database.Where
	w.And(`s.user_id = ? AND s.notification_level = 'watching'`, q.UserID)
	if !q.IncludeNSFW {
		w.And(`t.is_nsfw = false`)
	}
	if q.HasUnread {
		w.And(`EXISTS (SELECT 1 ` + unreadReplies + `)`)
	}
	if q.Pos != nil {
		w.And(`(s.activity_at, s.topic_id) < (?, ?)`, q.Pos.ActivityAt, q.Pos.TopicID)
	}
	tail := w.Bind(` ORDER BY s.activity_at DESC, s.topic_id DESC LIMIT ?`, q.Limit+1)
	return database.Rows[SubscribedTopicRow](ctx, r.pool, `SELECT `+model.RowColumns(`t`, model.SortBy{})+`, t.access_scope, t.hidden_by,
		s.last_read_floor, s.activity_at,
		(SELECT COUNT(*) `+unreadReplies+`) AS unread_count,
		(SELECT MIN(r.floor) `+unreadReplies+`) AS first_unread_floor
		FROM topic_subscription s JOIN topic t ON t.id = s.topic_id`+w.SQL()+tail, w.Args()...)
}
