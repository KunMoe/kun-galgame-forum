package repository

import (
	"context"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/message/model"
	"kun-galgame-api/internal/platform/message/repository/sqlcgen"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MessageRepository struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewMessageRepository(pool *pgxpool.Pool) *MessageRepository {
	return &MessageRepository{pool: pool, q: sqlcgen.New(pool)}
}

func (r *MessageRepository) Ready() bool { return r != nil && r.pool != nil }

// Pool is where a notice goes when it is not part of a caller's transaction.
func (r *MessageRepository) Pool() database.Conn { return r.pool }

// InsertOnce writes a notice unless the same sender already told the receiver
// the same thing about the same subject.
func InsertOnce(ctx context.Context, db database.Conn, m *model.Message) error {
	var created *time.Time
	if !m.CreatedAt.IsZero() {
		created = &m.CreatedAt
	}
	return sqlcgen.New(db).InsertOnce(ctx, sqlcgen.InsertOnceParams{
		SenderID: m.SenderID, ReceiverID: m.ReceiverID, Type: m.Type, Content: m.Content, Link: m.Link,
		SubjectKind: m.SubjectKind, SubjectID: m.SubjectID, RootKind: m.RootKind, RootID: m.RootID, CreatedAt: created,
	})
}

// Insert always adds a row, for a notice the receiver should get every time.
func Insert(ctx context.Context, db database.Conn, m *model.Message) error {
	return sqlcgen.New(db).Insert(ctx, sqlcgen.InsertParams{
		SenderID: m.SenderID, ReceiverID: m.ReceiverID, Type: m.Type, Content: m.Content, Link: m.Link,
		SubjectKind: m.SubjectKind, SubjectID: m.SubjectID, RootKind: m.RootKind, RootID: m.RootID,
	})
}

// HasLink says whether anyone already sent the receiver a notice of this type
// about link.
func HasLink(ctx context.Context, db database.Conn, receiverID int, msgType, link string) (bool, error) {
	return sqlcgen.New(db).HasLink(ctx, sqlcgen.HasLinkParams{ReceiverID: receiverID, Type: msgType, Link: link})
}

func (r *MessageRepository) UpsertCommunityMirror(ctx context.Context, m *model.Message) error {
	return r.q.UpsertCommunityMirror(ctx, sqlcgen.UpsertCommunityMirrorParams{
		Content: m.Content, Link: m.Link, Status: m.Status, Type: m.Type, SenderID: m.SenderID, ReceiverID: m.ReceiverID,
		CreatedAt: m.CreatedAt, CommunityNotificationID: m.CommunityNotificationID, CommunitySeq: m.CommunitySeq,
		CommunityThreadID: m.CommunityThreadID, CommunityPostNumber: m.CommunityPostNumber,
		ItemCount: m.ItemCount, ActorCount: m.ActorCount,
		SubjectKind: m.SubjectKind, SubjectID: m.SubjectID, RootKind: m.RootKind, RootID: m.RootID,
	})
}

func (r *MessageRepository) DeleteCommunityMirror(ctx context.Context, id, seq int64) error {
	return r.q.DeleteCommunityMirror(ctx, sqlcgen.DeleteCommunityMirrorParams{CommunityNotificationID: &id, Seq: &seq})
}

func (r *MessageRepository) MaxCommunitySeq(ctx context.Context) (int64, error) {
	return r.q.MaxCommunitySeq(ctx)
}

func (r *MessageRepository) MarkCommunityThreadRead(ctx context.Context, receiverID int, threadID int64, lastRead int32) error {
	upTo := int(lastRead)
	return r.q.MarkCommunityThreadRead(ctx, sqlcgen.MarkCommunityThreadReadParams{
		ReceiverID: receiverID, ThreadID: &threadID, LastRead: &upTo,
	})
}

func (r *MessageRepository) DeleteReadBefore(ctx context.Context, cutoff time.Time, batch int) (int64, error) {
	var total int64
	for {
		n, err := r.q.DeleteReadBefore(ctx, sqlcgen.DeleteReadBeforeParams{Cutoff: cutoff, Batch: batch})
		total += n
		if err != nil || n < int64(batch) {
			return total, err
		}
	}
}

type V1NotificationRow = sqlcgen.ListNotificationsRow

type V1NotificationPos struct {
	Created time.Time
	ID      int
}

// FindMutedTypes is empty for an account this site has never seen.
func (r *MessageRepository) FindMutedTypes(ctx context.Context, userID int) ([]string, error) {
	keys, err := r.q.ListMutedTypes(ctx, userID)
	if database.NoRows(err) {
		return nil, nil
	}
	return keys, err
}

func orEmpty(types []string) []string {
	if types == nil {
		return []string{}
	}
	return types
}

func (r *MessageRepository) FindNotificationsKeyset(
	ctx context.Context,
	receiverID int,
	muted bool,
	mutedTypes []string,
	onlyType string,
	pos *V1NotificationPos,
	limit int,
) ([]V1NotificationRow, error) {
	in := sqlcgen.ListNotificationsParams{
		ReceiverID: receiverID, MutedTypes: orEmpty(mutedTypes), IsMuted: muted, OnlyType: onlyType, PageLimit: limit,
	}
	if pos != nil {
		in.BeforeCreated, in.BeforeID = &pos.Created, pos.ID
	}
	return r.q.ListNotifications(ctx, in)
}

func (r *MessageRepository) CountUnreadPartition(ctx context.Context, receiverID int, muted bool, mutedTypes []string) (int, error) {
	return r.q.CountUnread(ctx, sqlcgen.CountUnreadParams{ReceiverID: receiverID, MutedTypes: orEmpty(mutedTypes), IsMuted: muted})
}

func (r *MessageRepository) MarkReadUpTo(
	ctx context.Context,
	receiverID, upToID int,
	muted bool,
	mutedTypes []string,
) (marked int, mirrorIDs []int64, unread int, err error) {
	err = database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		ids, err := q.MarkReadUpTo(ctx, sqlcgen.MarkReadUpToParams{
			ReceiverID: receiverID, UpToID: upToID, MutedTypes: orEmpty(mutedTypes), IsMuted: muted,
		})
		if err != nil {
			return err
		}
		marked, mirrorIDs = len(ids), []int64{}
		for _, id := range ids {
			if id != nil && *id > 0 {
				mirrorIDs = append(mirrorIDs, *id)
			}
		}
		unread, err = q.CountUnread(ctx, sqlcgen.CountUnreadParams{ReceiverID: receiverID, MutedTypes: orEmpty(mutedTypes), IsMuted: muted})
		return err
	})
	return marked, mirrorIDs, unread, err
}

func (r *MessageRepository) FindNotification(ctx context.Context, id, receiverID int) (*V1NotificationRow, error) {
	row, err := r.q.GetNotification(ctx, sqlcgen.GetNotificationParams{ID: id, ReceiverID: receiverID})
	if database.NoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := V1NotificationRow(row)
	return &out, nil
}

func (r *MessageRepository) DeleteNotification(ctx context.Context, id, receiverID int) (status string, communityID *int64, found bool, err error) {
	row, err := r.q.DeleteNotification(ctx, sqlcgen.DeleteNotificationParams{ID: id, ReceiverID: receiverID})
	if database.NoRows(err) {
		return "", nil, false, nil
	}
	if err != nil {
		return "", nil, false, err
	}
	if row.CommunityNotificationID != nil && *row.CommunityNotificationID > 0 {
		communityID = row.CommunityNotificationID
	}
	return row.Status, communityID, true, nil
}
