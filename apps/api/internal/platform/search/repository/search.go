package repository

import (
	"context"
	"log/slog"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/topic/access"
	topicRepo "kun-galgame-api/internal/platform/topic/repository"
	"kun-galgame-api/pkg/sqllike"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SearchRepository struct {
	pool *pgxpool.Pool
}

func NewSearchRepository(pool *pgxpool.Pool) *SearchRepository {
	return &SearchRepository{pool: pool}
}

// CountUserPosts is what a user result shows besides a name and a bio: how much
// of the forum this account actually wrote. OAuth's /users/search cannot answer
// it — the counts are local.
func (r *SearchRepository) CountUserPosts(ctx context.Context, userIDs []int, authenticated bool) (topics, replies map[int]int) {
	topics, replies = map[int]int{}, map[int]int{}
	if len(userIDs) == 0 {
		return topics, replies
	}
	type countRow struct {
		UserID int
		Total  int
	}
	for _, lane := range []struct {
		table string
		where string
		out   map[int]int
	}{
		{"topic", "status != 1 AND " + access.SharedListPredicate("", authenticated), topics},
		{"topic_reply", "status = 0", replies},
	} {
		rows, err := database.Rows[countRow](ctx, r.pool, `SELECT user_id, COUNT(*) AS total FROM `+lane.table+
			` WHERE user_id = ANY($1::int[]) AND `+lane.where+` GROUP BY user_id`, userIDs)
		if err != nil {
			slog.Warn("search: post counts not read", "table", lane.table, "error", err)
		}
		for _, row := range rows {
			lane.out[row.UserID] = row.Total
		}
	}
	return topics, replies
}

type V1Query struct {
	Keywords      []string
	Offset        int
	Limit         int
	Authenticated bool
	IncludeNSFW   bool
	Section       string
	Order         TopicOrder
}

type TopicOrder string

const (
	OrderRelevance TopicOrder = ""
	OrderNewest    TopicOrder = "newest"
	OrderActive    TopicOrder = "active"
	OrderViews     TopicOrder = "views"
	OrderLikes     TopicOrder = "likes"
)

var topicOrderColumns = map[TopicOrder]string{
	OrderNewest: "t.created",
	OrderActive: "t.status_update_time",
	OrderViews:  "t.view",
	OrderLikes:  "t.like_count",
}

type PostRow struct {
	ID          int
	TopicID     int
	TopicTitle  string
	TopicUserID int
	Content     string
	Floor       int
	UserID      int
	Created     time.Time
}

func topicVisible(alias string, q V1Query) string {
	where := alias + ".status != 1 AND " + access.SharedListPredicate(alias, q.Authenticated)
	if !q.IncludeNSFW {
		where += " AND " + alias + ".is_nsfw = false"
	}
	return where
}

func (r *SearchRepository) SearchTopicRowsV1(ctx context.Context, q V1Query) ([]topicRepo.TopicKeysetRow, int64, error) {
	var w database.Where
	w.And(topicVisible("t", q))
	for _, kw := range q.Keywords {
		like, op := "%"+kw+"%", sqllike.Op(kw)
		w.And(`t.title `+op+` ? OR t.content `+op+` ? OR t.category `+op+` ?`, like, like, like)
	}
	if q.Section != "" {
		w.And(`t.id IN (SELECT tsr.topic_id FROM topic_section_relation tsr
			JOIN topic_section ts ON ts.id = tsr.topic_section_id WHERE ts.name = ?)`, q.Section)
	}
	total, err := database.Value[int64](ctx, r.pool, `SELECT COUNT(*) FROM topic t`+w.SQL(), w.Args()...)
	if err != nil {
		return nil, 0, err
	}
	var order string
	if col, ok := topicOrderColumns[q.Order]; ok {
		order = col + ` DESC, t.id DESC`
	} else {
		score, args := topicRelevance(q.Keywords)
		order = w.Bind(score, args...) + ` DESC, t.status_update_time DESC, t.id DESC`
	}
	tail := ` ORDER BY ` + order + w.Bind(` LIMIT ? OFFSET ?`, q.Limit, q.Offset)
	rows, err := database.Rows[topicRepo.TopicKeysetRow](ctx, r.pool,
		`SELECT `+topicRepo.RowColumns(`t`, topicRepo.SortBy{})+` FROM topic t`+w.SQL()+tail, w.Args()...)
	return rows, total, err
}

func (r *SearchRepository) searchPostRowsV1(ctx context.Context, table, alias string, withFloor bool, q V1Query) ([]PostRow, int64, error) {
	col := alias + ".content"
	from := table + " " + alias + " JOIN topic t ON t.id = " + alias + ".topic_id"
	var w database.Where
	w.And(alias + `.status = 0`)
	w.And(topicVisible("t", q))
	for _, kw := range q.Keywords {
		w.And(col+` `+sqllike.Op(kw)+` ?`, "%"+kw+"%")
	}
	total, err := database.Value[int64](ctx, r.pool, `SELECT COUNT(*) FROM `+from+w.SQL(), w.Args()...)
	if err != nil {
		return nil, 0, err
	}
	floor := `0`
	if withFloor {
		floor = alias + `.floor`
	}
	score, args := contentRelevance(col, q.Keywords)
	tail := ` ORDER BY ` + w.Bind(score, args...) + ` DESC, ` + alias + `.created DESC, ` + alias + `.id DESC` +
		w.Bind(` LIMIT ? OFFSET ?`, q.Limit, q.Offset)
	rows, err := database.Rows[PostRow](ctx, r.pool, `SELECT `+alias+`.id, `+alias+`.topic_id, t.title AS topic_title,
		t.user_id AS topic_user_id, `+col+` AS content, `+floor+` AS floor, `+alias+`.user_id, `+alias+`.created
		FROM `+from+w.SQL()+tail, w.Args()...)
	return rows, total, err
}

func (r *SearchRepository) SearchReplyRowsV1(ctx context.Context, q V1Query) ([]PostRow, int64, error) {
	return r.searchPostRowsV1(ctx, "topic_reply", "r", true, q)
}

func (r *SearchRepository) SearchCommentRowsV1(ctx context.Context, q V1Query) ([]PostRow, int64, error) {
	return r.searchPostRowsV1(ctx, "topic_comment", "c", false, q)
}
