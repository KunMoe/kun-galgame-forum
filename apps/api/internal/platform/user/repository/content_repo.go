package repository

import (
	"context"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/user/repository/sqlcgen"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserContentRepository struct {
	db database.Conn
	q  *sqlcgen.Queries
}

func NewUserContentRepository(pool *pgxpool.Pool) *UserContentRepository {
	return &UserContentRepository{db: pool, q: sqlcgen.New(pool)}
}

type LikedPostRow = sqlcgen.ListLikedPostsRow

func (r *UserContentRepository) ListUserLikedPosts(ctx context.Context, userID int, afterID int64, limit int) ([]LikedPostRow, error) {
	return r.q.ListLikedPosts(ctx, sqlcgen.ListLikedPostsParams{UserID: userID, BeforeID: afterID, PageLimit: limit})
}

// listSpec is one profile list: what it selects from, and the filters the
// request chose.
type listSpec struct {
	from    string
	where   database.Where
	columns string
	order   string
}

func pageOf[T any](ctx context.Context, db database.Conn, s listSpec, offset, limit int) ([]T, int, error) {
	total, err := database.Value[int](ctx, db, `SELECT COUNT(*) FROM `+s.from+s.where.SQL(), s.where.Args()...)
	if err != nil {
		return nil, 0, err
	}
	page := s.where.Bind(` ORDER BY `+s.order+` LIMIT ? OFFSET ?`, limit, offset)
	rows, err := database.Rows[T](ctx, db, `SELECT `+s.columns+` FROM `+s.from+s.where.SQL()+page, s.where.Args()...)
	return rows, total, err
}
