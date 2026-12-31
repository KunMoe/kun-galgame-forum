// Package repository holds the outboxes behind what the forum tells the
// community service: activities, and how the subject of a thread looks.
package repository

import (
	"context"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/activity/push/repository/sqlcgen"
	feedRepo "kun-galgame-api/internal/platform/activity/repository"
	"kun-galgame-api/internal/platform/topic/access"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: sqlcgen.New(pool)}
}

func (s *Store) Ready() bool { return s != nil && s.pool != nil }

type Key struct {
	Type     string
	SourceID int
}

type (
	Claim   = sqlcgen.ActivityPushQueue
	SentRow = sqlcgen.ListSentRow
)

type FeedRecord struct {
	feedRepo.FeedRow
	IsNSFW bool
}

func (s *Store) Claim(ctx context.Context, limit int) ([]Claim, error) {
	return s.q.ListQueued(ctx, limit)
}

// Community shows a pushed activity to everyone on every site, so only what an
// anonymous reader may see here is sent; a row outside it reads as absent and
// is tombstoned if it was sent before.
var fromPublicFeed = `SELECT fa.id AS row_id, fa.type AS type_str, fa.source_id, fa.user_id, fa.work_id,
		fa.content, fa.link, fa.created, fa.created AS bumped, fa.is_nsfw
	FROM feed_activity fa WHERE ` + access.SharedListPredicate("fa", false)

func split(keys []Key) (types []string, sourceIDs []int) {
	for _, k := range keys {
		types, sourceIDs = append(types, k.Type), append(sourceIDs, k.SourceID)
	}
	return types, sourceIDs
}

func (s *Store) FeedByKeys(ctx context.Context, keys []Key) (map[Key]FeedRecord, error) {
	out := map[Key]FeedRecord{}
	if len(keys) == 0 {
		return out, nil
	}
	types, sourceIDs := split(keys)
	rows, err := database.Rows[FeedRecord](ctx, s.pool, fromPublicFeed+` AND (fa.type, fa.source_id) IN (SELECT unnest($1::text[]), unnest($2::int[]))`, types, sourceIDs)
	for _, r := range rows {
		out[Key{Type: r.TypeStr, SourceID: r.SourceID}] = r
	}
	return out, err
}

// PageFeed walks the feed rows of these types in key order, for the reconcile.
func (s *Store) PageFeed(ctx context.Context, types []string, after *Key, limit int) ([]FeedRecord, error) {
	if after == nil {
		after = &Key{}
	}
	return database.Rows[FeedRecord](ctx, s.pool, fromPublicFeed+` AND fa.type = ANY($1::text[])
		AND (fa.type, fa.source_id) > ($2, $3) ORDER BY fa.type, fa.source_id LIMIT $4`, types, after.Type, after.SourceID, limit)
}

func (s *Store) SentByKeys(ctx context.Context, keys []Key) (map[Key]SentRow, error) {
	out := map[Key]SentRow{}
	if len(keys) == 0 {
		return out, nil
	}
	types, sourceIDs := split(keys)
	rows, err := s.q.ListSent(ctx, sqlcgen.ListSentParams{Types: types, SourceIds: sourceIDs})
	for _, r := range rows {
		out[Key{Type: r.Type, SourceID: r.SourceID}] = r
	}
	return out, err
}

func (s *Store) SaveSent(ctx context.Context, k Key, actorID int, rev int64, removed bool) error {
	return s.q.SaveSent(ctx, sqlcgen.SaveSentParams{Type: k.Type, SourceID: k.SourceID, ActorID: actorID, Revision: rev, Removed: removed})
}

func (s *Store) Ack(ctx context.Context, c Claim) error {
	return s.q.Ack(ctx, sqlcgen.AckParams{Type: c.Type, SourceID: c.SourceID, Enqueued: c.Enqueued})
}

func (s *Store) Requeue(ctx context.Context, k Key) error {
	return s.q.Requeue(ctx, sqlcgen.RequeueParams{Type: k.Type, SourceID: k.SourceID})
}

func (s *Store) Enqueue(ctx context.Context, k Key) error {
	return s.q.Enqueue(ctx, sqlcgen.EnqueueParams{Type: k.Type, SourceID: k.SourceID})
}
