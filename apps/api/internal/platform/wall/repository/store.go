package repository

import (
	"context"
	"errors"
	"math"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	msgModel "kun-galgame-api/internal/platform/message/model"
	msgRepo "kun-galgame-api/internal/platform/message/repository"
	"kun-galgame-api/internal/platform/wall/repository/sqlcgen"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("wall: row not found")

type Store struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: sqlcgen.New(pool)}
}

func (s *Store) Conn() database.Conn { return s.pool }

func one[T any](row T, err error) (*T, error) {
	if database.NoRows(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (s *Store) ownerOf(ctx context.Context, table string, id int) (int, error) {
	owner, err := database.Value[int](ctx, s.pool, `SELECT user_id FROM `+table+` WHERE id = $1`, id)
	if database.NoRows(err) {
		return 0, ErrNotFound
	}
	return owner, err
}

func (s *Store) RatingAuthor(ctx context.Context, id int) (int, error) {
	return s.ownerOf(ctx, `galgame_rating`, id)
}

func (s *Store) ResourceOwner(ctx context.Context, id int) (int, error) {
	return s.ownerOf(ctx, `galgame_resource`, id)
}

func (s *Store) ToolsetOwner(ctx context.Context, id int) (int, error) {
	return s.ownerOf(ctx, `galgame_toolset`, id)
}

var onHiddenWorkSQL = map[string]string{
	"galgame_rating": `SELECT t.id FROM galgame_rating t JOIN galgame g ON g.id = t.work_id
		WHERE t.id = ANY($1::int[]) AND NOT g.catalog_rendered`,
	"galgame_resource": `SELECT t.id FROM galgame_resource t JOIN galgame g ON g.id = t.work_id
		WHERE t.id = ANY($1::int[]) AND NOT g.catalog_rendered`,
	"galgame_quiz": `SELECT DISTINCT t.quiz_id FROM galgame_quiz_galgame t JOIN galgame g ON g.id = t.work_id
		WHERE t.quiz_id = ANY($1::int[]) AND NOT g.catalog_rendered`,
	"galgame_walkthrough": `SELECT DISTINCT t.id FROM (
			SELECT substring(fa.link FROM '^/galgame-walkthrough/([0-9]{1,18})$')::bigint AS id, fa.work_id
			FROM feed_activity fa WHERE fa.type = 'GALGAME_WALKTHROUGH_COMMENT_CREATION'
		) t JOIN galgame g ON g.id = t.work_id
		WHERE t.id = ANY($1::bigint[]) AND NOT g.catalog_rendered`,
}

func (s *Store) WorkHidden(ctx context.Context, workID int) (bool, error) {
	return s.q.IsWorkHidden(ctx, workID)
}

func (s *Store) OnHiddenWorks(ctx context.Context, subjectType string, ids []int) (map[int]bool, error) {
	sql, tied := onHiddenWorkSQL[subjectType]
	if !tied || len(ids) == 0 {
		return map[int]bool{}, nil
	}
	hidden, err := database.Column[int](ctx, s.pool, sql, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[int]bool, len(hidden))
	for _, id := range hidden {
		out[id] = true
	}
	return out, nil
}

type (
	Quiz    = sqlcgen.GetQuizRow
	Website = sqlcgen.GetWebsiteRow
)

func (s *Store) Quiz(ctx context.Context, id int) (*Quiz, error) {
	return one(s.q.GetQuiz(ctx, id))
}

func (s *Store) HasAnswered(ctx context.Context, quizID, userID int) (bool, error) {
	return s.q.HasAnswered(ctx, sqlcgen.HasAnsweredParams{QuizID: quizID, UserID: userID})
}

func (s *Store) Website(ctx context.Context, id int) (*Website, error) {
	return one(s.q.GetWebsite(ctx, id))
}

func (s *Store) LikeCounts(ctx context.Context, postIDs []int64) (map[int64]int, error) {
	out := make(map[int64]int, len(postIDs))
	if len(postIDs) == 0 {
		return out, nil
	}
	rows, err := s.q.CountLikes(ctx, postIDs)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.PostID] = r.N
	}
	return out, nil
}

func (s *Store) LikedSet(ctx context.Context, userID int, postIDs []int64) (map[int64]bool, error) {
	out := make(map[int64]bool, len(postIDs))
	if userID <= 0 || len(postIDs) == 0 {
		return out, nil
	}
	ids, err := s.q.ListLiked(ctx, sqlcgen.ListLikedParams{UserID: userID, PostIds: postIDs})
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

func (s *Store) EnsureLike(ctx context.Context, postID int64, userID int) error {
	return s.q.AddLike(ctx, sqlcgen.AddLikeParams{PostID: postID, UserID: userID})
}

func (s *Store) RemoveLike(ctx context.Context, postID int64, userID int) error {
	return s.q.RemoveLike(ctx, sqlcgen.RemoveLikeParams{PostID: postID, UserID: userID})
}

func (s *Store) BumpGalgame(ctx context.Context, workID, delta int) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if delta > 0 {
			if err := q.EnsureWork(ctx, workID); err != nil {
				return err
			}
		}
		return q.BumpWorkComments(ctx, sqlcgen.BumpWorkCommentsParams{Delta: delta, ID: workID})
	})
}

func (s *Store) BumpCount(ctx context.Context, table string, id, delta int) error {
	_, err := s.pool.Exec(ctx, `UPDATE `+table+` SET comment_count = GREATEST(comment_count + $1, 0) WHERE id = $2`, delta, id)
	return err
}

func (s *Store) InsertMessageOnce(ctx context.Context, m *msgModel.Message) error {
	return msgRepo.InsertOnce(ctx, s.pool, m)
}

// The feed keys rows by an int4 source id; a community post id beyond it
// cannot be represented, so the row is skipped rather than truncated.
func (s *Store) FeedUpsert(ctx context.Context, feedType string, postID int64, userID, workID int, content, link string, nsfw bool, created time.Time) error {
	if postID > math.MaxInt32 {
		return nil
	}
	return s.q.UpsertFeed(ctx, sqlcgen.UpsertFeedParams{
		Type: feedType, SourceID: int(postID), UserID: userID, WorkID: workID,
		Content: content, Link: link, IsNSFW: nsfw, CreatedAt: created,
	})
}

func (s *Store) FeedDelete(ctx context.Context, feedType string, postID int64) error {
	if postID > math.MaxInt32 {
		return nil
	}
	return s.q.DeleteFeed(ctx, sqlcgen.DeleteFeedParams{Type: feedType, SourceID: int(postID)})
}

// LegacyFeedID is the id a comment had before it moved to community, or 0.
func (s *Store) LegacyFeedID(ctx context.Context, galgame bool, source string, postID int64) (int, error) {
	var id int
	var err error
	if galgame {
		id, err = s.q.GetLegacyGalgameComment(ctx, postID)
	} else {
		id, err = s.q.GetLegacyResourceComment(ctx, sqlcgen.GetLegacyResourceCommentParams{Source: source, PostID: postID})
	}
	if database.NoRows(err) {
		return 0, nil
	}
	return id, err
}
