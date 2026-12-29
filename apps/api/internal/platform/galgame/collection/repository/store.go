package repository

import (
	"context"
	"errors"
	"math"
	"strconv"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/galgame/collection/repository/sqlcgen"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("collection alias not found")

const (
	FeedCollectionCreation     = "COLLECTION_CREATION"
	FeedCollectionWorkAddition = "COLLECTION_WORK_ADDITION"
	FeedCollectionComment      = "COLLECTION_COMMENT_CREATION"
)

type Store struct {
	q *sqlcgen.Queries
}

func NewStore(pool *pgxpool.Pool) *Store { return &Store{q: sqlcgen.New(pool)} }

type Alias = sqlcgen.GetAliasRow

func (s *Store) AliasByID(ctx context.Context, id int) (*Alias, error) {
	row, err := s.q.GetAlias(ctx, id)
	if database.NoRows(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (s *Store) BumpView(ctx context.Context, folderID int64) (int, error) {
	n, err := s.q.BumpView(ctx, folderID)
	return int(min(n, math.MaxInt32)), err
}

func (s *Store) Views(ctx context.Context, folderIDs []int64) (map[int64]int, error) {
	out := make(map[int64]int, len(folderIDs))
	if len(folderIDs) == 0 {
		return out, nil
	}
	rows, err := s.q.ListViews(ctx, folderIDs)
	for _, r := range rows {
		out[r.CatalogFolderID] = int(min(r.ViewCount, math.MaxInt32))
	}
	return out, err
}

// FeedEntry is one line of the home feed about a collection.
type FeedEntry struct {
	Type     string
	FolderID int64
	UserID   int
	WorkID   int
	Content  string
	NSFW     bool
	At       time.Time
}

// feed_activity.source_id is an int; a catalog folder id that outgrows it is
// left out of the feed rather than truncated onto someone else's row.
func (e FeedEntry) fits() bool { return e.FolderID > 0 && e.FolderID <= math.MaxInt32 }

func (s *Store) UpsertFeed(ctx context.Context, e FeedEntry) error {
	if !e.fits() {
		return nil
	}
	return s.q.UpsertFeed(ctx, sqlcgen.UpsertFeedParams{
		Type: e.Type, SourceID: int(e.FolderID), UserID: e.UserID, WorkID: e.WorkID,
		Content: e.Content, Link: link(e.FolderID), IsNSFW: e.NSFW, At: e.At,
	})
}

func (s *Store) DeleteFeed(ctx context.Context, folderID int64) error {
	return s.q.DeleteFeed(ctx, sqlcgen.DeleteFeedParams{
		Types: []string{FeedCollectionCreation, FeedCollectionWorkAddition, FeedCollectionComment}, Link: link(folderID),
	})
}

func link(folderID int64) string { return "/collection/" + strconv.FormatInt(folderID, 10) }
