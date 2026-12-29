package repository

import (
	"context"
	"encoding/json"
	"errors"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/galgame/rating/repository/sqlcgen"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("rating not found")

type Store struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: sqlcgen.New(pool)}
}

type Record = sqlcgen.GalgameRating

type Query struct {
	WorkID       int
	AuthorID     int
	SpoilerLevel string
	// AuthorState and AuthorCompletion filter on the author's current play
	// state; an empty AuthorState filters nothing, a nil completion means none.
	AuthorState      string
	AuthorCompletion *string
	GameType         string
	SFWOnly          bool
	SortColumn       string
	Descending       bool
	Offset           int
	Limit            int
}

var sortColumns = map[string]string{
	"created": "r.created",
	"view":    "r.view",
	"overall": "r.overall",
}

const listFrom = ` FROM galgame_rating r LEFT JOIN galgame g ON g.id = r.work_id`

// where reads every mirrored rating, including those on works the forum has no
// local row for yet: such a work counts as rendered, and as adult for the SFW
// gate, the way a missing content_limit does everywhere else.
func (q Query) where() *database.Where {
	w := &database.Where{}
	w.And("COALESCE(g.catalog_rendered, true)")
	if q.WorkID > 0 {
		w.And("r.work_id = ?", q.WorkID)
	}
	if q.AuthorID > 0 {
		w.And("r.user_id = ?", q.AuthorID)
	}
	if q.SpoilerLevel != "" {
		w.And("r.spoiler_level = ?", q.SpoilerLevel)
	}
	if q.AuthorState != "" {
		w.And("r.author_state = ? AND r.author_completion IS NOT DISTINCT FROM ?", q.AuthorState, q.AuthorCompletion)
	}
	if q.GameType != "" {
		raw, _ := json.Marshal([]string{q.GameType})
		w.And("r.galgame_type @> ?::jsonb", string(raw))
	}
	if q.SFWOnly {
		w.And("g.content_limit = 'sfw'")
	}
	return w
}

func (s *Store) List(ctx context.Context, q Query) ([]Record, int, error) {
	w := q.where()
	from := listFrom + w.SQL()
	total, err := database.Value[int](ctx, s.pool, "SELECT COUNT(*)"+from, w.Args()...)
	if err != nil {
		return nil, 0, err
	}
	col, ok := sortColumns[q.SortColumn]
	if !ok {
		col = sortColumns["created"]
	}
	dir := " ASC"
	if q.Descending {
		dir = " DESC"
	}
	page := w.Bind(" ORDER BY "+col+dir+", r.id"+dir+" LIMIT ? OFFSET ?", q.Limit, q.Offset)
	rows, err := database.Rows[Record](ctx, s.pool, "SELECT "+database.Columns[Record]("r")+from+page, w.Args()...)
	return rows, total, err
}

func (s *Store) Get(ctx context.Context, id int) (Record, error) {
	row, err := s.q.GetRating(ctx, id)
	if database.NoRows(err) {
		return Record{}, ErrNotFound
	}
	return row, err
}

func (s *Store) GetMany(ctx context.Context, ids []int) ([]Record, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return s.q.ListRatings(ctx, ids)
}

func (s *Store) IncrementView(ctx context.Context, id int) error { return s.q.BumpView(ctx, id) }

func (s *Store) RecentLikers(ctx context.Context, ratingID, limit int) ([]int, error) {
	return s.q.ListRecentLikers(ctx, sqlcgen.ListRecentLikersParams{RatingID: ratingID, PageLimit: limit})
}

func (s *Store) LikedSet(ctx context.Context, userID int, ratingIDs []int) (map[int]bool, error) {
	out := make(map[int]bool, len(ratingIDs))
	if userID <= 0 || len(ratingIDs) == 0 {
		return out, nil
	}
	ids, err := s.q.ListLiked(ctx, sqlcgen.ListLikedParams{UserID: userID, Ids: ratingIDs})
	for _, id := range ids {
		out[id] = true
	}
	return out, err
}

// SetGameTypes stores the game types the author filed the work under, which
// only the forum keeps.
func (s *Store) SetGameTypes(ctx context.Context, id int, types json.RawMessage) error {
	return s.q.SetGameTypes(ctx, sqlcgen.SetGameTypesParams{Types: types, ID: id})
}

func (s *Store) UserRatingIDs(ctx context.Context, userID int) ([]int, error) {
	return s.q.ListUserRatingIDs(ctx, userID)
}

func (s *Store) CountReviewsWithMinLength(ctx context.Context, userID, minLen int) (int64, error) {
	return s.q.CountLongReviews(ctx, sqlcgen.CountLongReviewsParams{UserID: userID, MinLength: minLen})
}

// Tx is what a reader's like may do inside one transaction.
type Tx struct {
	conn database.Conn
	q    *sqlcgen.Queries
}

func (s *Store) InTx(ctx context.Context, fn func(tx *Tx) error) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error { return fn(&Tx{conn: tx, q: s.q.WithTx(tx)}) })
}

// Conn hands the transaction to another module's write.
func (tx *Tx) Conn() database.Conn { return tx.conn }

// SetLike returns the id of the like row it inserted or deleted, or 0 when the
// row was already in the wanted state; only a change moves the counter.
func (tx *Tx) SetLike(ctx context.Context, ratingID, userID int, want bool) (int, error) {
	var ids []int
	var err error
	delta := 1
	if want {
		ids, err = tx.q.AddLike(ctx, sqlcgen.AddLikeParams{RatingID: ratingID, UserID: userID})
	} else {
		delta = -1
		ids, err = tx.q.RemoveLike(ctx, sqlcgen.RemoveLikeParams{RatingID: ratingID, UserID: userID})
	}
	if err != nil || len(ids) == 0 {
		return 0, err
	}
	return ids[0], tx.q.AdjustLikeCount(ctx, sqlcgen.AdjustLikeCountParams{Delta: delta, ID: ratingID})
}
