package repository

import (
	"context"
	"fmt"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/topic/model"
	"kun-galgame-api/internal/platform/topic/repository/sqlcgen"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ReplyRepository struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewReplyRepository(pool *pgxpool.Pool) *ReplyRepository {
	return &ReplyRepository{pool: pool, q: sqlcgen.New(pool)}
}

func (r *ReplyRepository) FindByID(ctx context.Context, id int) (*model.TopicReply, error) {
	return one(r.q.GetReply(ctx, id))
}

func (r *ReplyRepository) FindRepliesByIDs(ctx context.Context, ids []int) ([]model.TopicReply, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return r.q.ListVisibleReplies(ctx, ids)
}

func (r *ReplyRepository) SetStatus(ctx context.Context, id, status int) error {
	return r.q.SetReplyStatus(ctx, sqlcgen.SetReplyStatusParams{Status: status, ID: id})
}

func (r *ReplyRepository) BestAndMostLikedReplies(ctx context.Context, topicID int, bestAnswerID *int, limit int) ([]model.TopicReply, error) {
	in := sqlcgen.ListBestRepliesParams{TopicID: topicID, PageLimit: limit}
	if bestAnswerID != nil {
		in.BestID = *bestAnswerID
	}
	return r.q.ListBestReplies(ctx, in)
}

// FloorByID is 0 for a reply that is gone. A comment read on its own does not
// know the floor of the reply it sits under, and the caller needs it to scroll a
// deep link to the right place; reading the reply whole would drag its body
// along for one integer.
func (r *ReplyRepository) FloorByID(ctx context.Context, replyID int) (int, error) {
	floor, err := r.q.GetReplyFloor(ctx, replyID)
	if database.NoRows(err) {
		return 0, nil
	}
	return floor, err
}

type ReplyKeysetPos struct {
	Floor int
	ID    int
}

type ReplyKeysetQuery struct {
	TopicID   int
	Direction string
	FromFloor int
	Limit     int
	Pos       *ReplyKeysetPos
}

func (r *ReplyRepository) FindKeyset(ctx context.Context, q ReplyKeysetQuery) ([]model.TopicReply, error) {
	dir := q.Direction
	if dir != "asc" && dir != "desc" {
		return nil, fmt.Errorf("unsupported reply sort direction %q", dir)
	}
	var w database.Where
	w.And(`r.topic_id = ? AND r.status = 0`, q.TopicID)
	if sql, arg, ok := FloorBound(dir, q.FromFloor); ok {
		w.And(`r.`+sql, arg)
	}
	if q.Pos != nil {
		cmp := `>`
		if dir == "desc" {
			cmp = `<`
		}
		w.And(`(r.floor, r.id) `+cmp+` (?, ?)`, q.Pos.Floor, q.Pos.ID)
	}
	tail := w.Bind(` ORDER BY r.floor `+dir+`, r.id `+dir+` LIMIT ?`, q.Limit+1)
	return database.Rows[model.TopicReply](ctx, r.pool,
		`SELECT `+database.Columns[model.TopicReply](`r`)+` FROM topic_reply r`+w.SQL()+tail, w.Args()...)
}

func FloorBound(direction string, fromFloor int) (sql string, arg int, ok bool) {
	if fromFloor <= 0 {
		return "", 0, false
	}
	if direction == "desc" {
		return "floor <= ?", fromFloor, true
	}
	return "floor >= ?", fromFloor, true
}
