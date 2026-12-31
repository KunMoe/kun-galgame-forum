package repository

import (
	"context"
	"fmt"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/message/repository/sqlcgen"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ChatRepository struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewChatRepository(pool *pgxpool.Pool) *ChatRepository {
	return &ChatRepository{pool: pool, q: sqlcgen.New(pool)}
}

func (r *ChatRepository) Ready() bool { return r != nil && r.pool != nil }

type V1ConversationRow struct {
	RoomID         int
	PeerID         int
	LastMessageAt  time.Time
	LastID         int
	LastSenderID   int
	LastContent    string
	LastIsRecall   bool
	LastRecallTime *time.Time
	LastCreated    time.Time
	MessageCount   int
	UnreadCount    int
}

type V1PeerUnread struct {
	PeerID      int
	UnreadCount int
}

type V1ConversationPos struct {
	LastMessageAt time.Time
	RoomID        int
}

type V1ChatMessageRow = sqlcgen.ListDirectMessagesRow

type V1MessagePos struct {
	ID int
}

func PrivateRoomName(a, b int) string {
	if a < b {
		return fmt.Sprintf("%d-%d", a, b)
	}
	return fmt.Sprintf("%d-%d", b, a)
}

// FindRoomByName answers 0 for a room nobody opened.
func (r *ChatRepository) FindRoomByName(ctx context.Context, name string) (int, error) {
	id, err := r.q.GetRoomID(ctx, name)
	if database.NoRows(err) {
		return 0, nil
	}
	return id, err
}

// peerOf joins the other side of a private room.
const peerOf = `JOIN LATERAL (
	SELECT p.user_id
	FROM chat_room_participant p
	WHERE p.chat_room_id = cr.id AND p.user_id <> me.user_id
	ORDER BY p.user_id
	LIMIT 1
) peer ON TRUE`

func (r *ChatRepository) conversations(ctx context.Context, userID int, more func(*database.Where) string) ([]V1ConversationRow, error) {
	var w database.Where
	head := w.Bind(`
SELECT
	cr.id AS room_id,
	peer.user_id AS peer_id,
	last.created AS last_message_at,
	last.id AS last_id,
	last.sender_id AS last_sender_id,
	last.content AS last_content,
	last.is_recall AS last_is_recall,
	last.recall_time AS last_recall_time,
	last.created AS last_created,
	(SELECT COUNT(*)::int FROM chat_message cm WHERE cm.chat_room_id = cr.id) AS message_count,
	(SELECT COUNT(*)::int FROM chat_message cm
	 WHERE cm.chat_room_id = cr.id
	   AND cm.sender_id <> ?
	   AND NOT EXISTS (
		SELECT 1 FROM chat_message_read_by rb
		WHERE rb.chat_message_id = cm.id AND rb.user_id = ?
	   )) AS unread_count
FROM chat_room_participant me
JOIN chat_room cr ON cr.id = me.chat_room_id
`+peerOf+`
JOIN LATERAL (
	SELECT cm.id, cm.sender_id, cm.content, cm.is_recall, cm.recall_time, cm.created
	FROM chat_message cm
	WHERE cm.chat_room_id = cr.id
	ORDER BY cm.id DESC
	LIMIT 1
) last ON TRUE`, userID, userID)
	w.And(`me.user_id = ?`, userID)
	tail := more(&w)
	return database.Rows[V1ConversationRow](ctx, r.pool, head+w.SQL()+tail, w.Args()...)
}

func (r *ChatRepository) FindConversationsKeyset(ctx context.Context, userID, limit int, pos *V1ConversationPos) ([]V1ConversationRow, error) {
	return r.conversations(ctx, userID, func(w *database.Where) string {
		if pos != nil {
			w.And(`(last.created, cr.id) < (?, ?)`, pos.LastMessageAt, pos.RoomID)
		}
		return w.Bind(` ORDER BY last.created DESC, cr.id DESC LIMIT ?`, limit)
	})
}

func (r *ChatRepository) UnreadByPeer(ctx context.Context, userID int) ([]V1PeerUnread, error) {
	return database.Rows[V1PeerUnread](ctx, r.pool, `
SELECT peer.user_id AS peer_id, COUNT(*)::int AS unread_count
FROM chat_room_participant me
JOIN chat_room cr ON cr.id = me.chat_room_id
`+peerOf+`
JOIN chat_message cm ON cm.chat_room_id = cr.id
WHERE me.user_id = $1
  AND cm.sender_id <> $1
  AND NOT EXISTS (
	SELECT 1 FROM chat_message_read_by rb
	WHERE rb.chat_message_id = cm.id AND rb.user_id = $1
  )
GROUP BY cr.id, peer.user_id`, userID)
}

func (r *ChatRepository) FindConversation(ctx context.Context, userID, peerID int) (*V1ConversationRow, error) {
	roomID, err := r.FindRoomByName(ctx, PrivateRoomName(userID, peerID))
	if err != nil || roomID == 0 {
		return nil, err
	}
	rows, err := r.conversations(ctx, userID, func(w *database.Where) string {
		w.And(`cr.id = ?`, roomID)
		return ``
	})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}

func (r *ChatRepository) FindDirectMessagesKeyset(ctx context.Context, roomID, limit int, pos *V1MessagePos) ([]V1ChatMessageRow, error) {
	in := sqlcgen.ListDirectMessagesParams{RoomID: roomID, PageLimit: limit}
	if pos != nil {
		in.BeforeID = pos.ID
	}
	return r.q.ListDirectMessages(ctx, in)
}

func (r *ChatRepository) FindDirectMessage(ctx context.Context, id, roomID int) (*V1ChatMessageRow, error) {
	row, err := r.q.GetDirectMessage(ctx, sqlcgen.GetDirectMessageParams{ID: id, RoomID: roomID})
	if database.NoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := V1ChatMessageRow(row)
	return &out, nil
}

// Private rooms are found by the unique name <smaller id>-<larger id>, which
// matches the participant pair in production and uses the name index.
func ensurePrivateRoom(ctx context.Context, q *sqlcgen.Queries, uid1, uid2 int) (id int, name string, err error) {
	name = PrivateRoomName(uid1, uid2)
	if err = q.EnsureRoom(ctx, name); err != nil {
		return 0, "", err
	}
	if id, err = q.GetRoomID(ctx, name); err != nil {
		return 0, "", fmt.Errorf("chat_room %s after insert: %w", name, err)
	}
	err = q.EnsureParticipants(ctx, sqlcgen.EnsureParticipantsParams{RoomID: id, UserIds: []int{uid1, uid2}})
	return id, name, err
}

func (r *ChatRepository) SendDirectMessage(ctx context.Context, senderID, peerID int, senderName, content string) (*V1ChatMessageRow, error) {
	var out V1ChatMessageRow
	err := database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		roomID, roomName, err := ensurePrivateRoom(ctx, q, senderID, peerID)
		if err != nil {
			return err
		}
		sent, err := q.SendMessage(ctx, sqlcgen.SendMessageParams{
			RoomID: roomID, RoomName: roomName, SenderID: senderID, ReceiverID: &peerID, Content: content,
		})
		if err != nil {
			return err
		}
		out = V1ChatMessageRow(sent)
		return q.SetRoomLast(ctx, sqlcgen.SetRoomLastParams{
			Content: content, Sent: &sent.CreatedAt, SenderID: &senderID, SenderName: senderName, RoomID: roomID,
		})
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *ChatRepository) RecallDirectMessage(ctx context.Context, id, roomID int, now time.Time) error {
	return database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if err := q.RecallMessage(ctx, sqlcgen.RecallMessageParams{RecallTime: &now, ID: id, RoomID: roomID}); err != nil {
			return err
		}
		return q.BlankRoomLast(ctx, sqlcgen.BlankRoomLastParams{RoomID: roomID, MessageID: id})
	})
}

func (r *ChatRepository) MarkDirectReadUpTo(ctx context.Context, userID, roomID, upToID int) (marked int, unread int, err error) {
	err = database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		n, err := q.MarkDirectRead(ctx, sqlcgen.MarkDirectReadParams{UserID: userID, RoomID: roomID, UpToID: upToID})
		if err != nil {
			return err
		}
		marked = int(n)
		unread, err = q.CountUnreadDirect(ctx, sqlcgen.CountUnreadDirectParams{RoomID: roomID, UserID: userID})
		return err
	})
	return marked, unread, err
}
