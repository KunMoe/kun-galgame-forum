package notify

import (
	"context"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/message/model"
	"kun-galgame-api/internal/platform/message/repository/sqlcgen"
)

// SendOnce writes a notice unless the same sender already told the receiver
// the same thing about the same subject.
func SendOnce(ctx context.Context, db database.Conn, m *model.Message) error {
	var created *time.Time
	if !m.CreatedAt.IsZero() {
		created = &m.CreatedAt
	}
	return sqlcgen.New(db).InsertOnce(ctx, sqlcgen.InsertOnceParams{
		SenderID: m.SenderID, ReceiverID: m.ReceiverID, Type: m.Type, Content: m.Content, Link: m.Link,
		SubjectKind: m.SubjectKind, SubjectID: m.SubjectID, RootKind: m.RootKind, RootID: m.RootID, CreatedAt: created,
	})
}

// Send always adds a row, for a notice the receiver should get every time.
func Send(ctx context.Context, db database.Conn, m *model.Message) error {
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
