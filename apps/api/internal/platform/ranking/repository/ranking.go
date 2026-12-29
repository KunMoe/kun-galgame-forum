package repository

import (
	"context"
	"strconv"

	"kun-galgame-api/internal/infrastructure/database"
	galgameModel "kun-galgame-api/internal/platform/galgame/model"
	"kun-galgame-api/internal/platform/topic/access"
	"kun-galgame-api/internal/platform/topic/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

const rankingBayesianPriorC = 10.0

type RankingRepository struct {
	pool *pgxpool.Pool
	// ratingPrior is the mean every work's score is pulled towards.
	ratingPrior func(ctx context.Context) float64
}

func NewRankingRepository(pool *pgxpool.Pool, ratingPrior func(ctx context.Context) float64) *RankingRepository {
	return &RankingRepository{pool: pool, ratingPrior: ratingPrior}
}

type RankedRow struct {
	ID      int
	Value   float64
	OwnerID int
}

var listedTopic = `t.status != 1 AND ` + access.SharedListPredicate("t", false)

var topicRankingColumns = map[string]string{
	"views":     "view",
	"replies":   "reply_count",
	"comments":  "comment_count",
	"likes":     "like_count",
	"upvotes":   "upvote_count",
	"favorites": "favorite_count",
}

func (r *RankingRepository) TopTopics(ctx context.Context, key string, includeNSFW bool, limit int) ([]model.TopicKeysetRow, error) {
	col := `t.` + topicRankingColumns[key]
	var w database.Where
	w.And(listedTopic)
	if !includeNSFW {
		w.And(`t.is_nsfw = false`)
	}
	tail := w.Bind(` ORDER BY `+col+` DESC, t.id DESC LIMIT ?`, limit)
	return database.Rows[model.TopicKeysetRow](ctx, r.pool,
		`SELECT `+model.RowColumns(`t`, model.SortBy{Int: col})+` FROM topic t`+w.SQL()+tail, w.Args()...)
}

var userRankingQueries = map[string]string{
	"moemoepoint": `SELECT user_id AS id, moemoepoint AS value FROM kungal_user_state`,
	"topics":      `SELECT t.user_id AS id, COUNT(*) AS value FROM topic t WHERE ` + listedTopic + ` GROUP BY t.user_id`,
	"replies": `SELECT r.user_id AS id, COUNT(*) AS value FROM topic_reply r JOIN topic t ON t.id = r.topic_id
		WHERE r.status = 0 AND ` + listedTopic + ` GROUP BY r.user_id`,
	"comments": `SELECT c.user_id AS id, COUNT(*) AS value FROM topic_comment c JOIN topic t ON t.id = c.topic_id
		WHERE c.status = 0 AND ` + listedTopic + ` GROUP BY c.user_id`,
	"resources": `SELECT r.user_id AS id, COUNT(*) AS value FROM galgame_resource r JOIN galgame g ON g.id = r.work_id
		WHERE r.status = 0 AND g.catalog_rendered GROUP BY r.user_id`,
}

func (r *RankingRepository) TopUsers(ctx context.Context, key string, limit int) ([]RankedRow, error) {
	return database.Rows[RankedRow](ctx, r.pool, `SELECT id, value::float8 AS value, id AS owner_id FROM (`+userRankingQueries[key]+`) ranked
		ORDER BY value DESC, id DESC LIMIT $1`, limit)
}

var workRankingColumns = map[string]string{
	"views":     "view",
	"likes":     "like_count",
	"favorites": "favorite_count",
	"resources": "resource_count",
}

func (r *RankingRepository) TopWorks(ctx context.Context, key string, includeNSFW, includeResourceless, includeAllOriginalLanguages bool, limit int, exclude []int) ([]RankedRow, error) {
	var w database.Where
	w.And(`g.published AND g.catalog_rendered`)
	// NOT IN (SELECT unnest) on purpose; see the same filter in galgame's list_repo.go.
	if len(exclude) > 0 {
		w.And(`g.id NOT IN (SELECT unnest(?::int[]))`, exclude)
	}
	if !includeAllOriginalLanguages {
		w.And(galgameModel.JaZhOriginalSQL)
	}
	if !includeNSFW {
		w.And(`g.content_limit = 'sfw'`)
	}
	if !includeResourceless {
		w.And(`EXISTS (SELECT 1 FROM galgame_resource gr WHERE gr.work_id = g.id)`)
	}
	from, value, order := `galgame g`, `g.`+workRankingColumns[key]+`::float8`, `g.`+workRankingColumns[key]
	if key == "rating" {
		c := strconv.FormatFloat(rankingBayesianPriorC, 'f', -1, 64)
		m := strconv.FormatFloat(r.ratingPrior(ctx), 'f', 6, 64)
		order = `(` + c + ` * ` + m + ` + rt.rsum) / (` + c + ` + rt.rcnt)`
		value = `ROUND((` + order + `)::numeric, 2)::float8`
		from += ` JOIN (SELECT work_id, SUM(overall) AS rsum, COUNT(*) AS rcnt FROM galgame_rating GROUP BY work_id) rt ON rt.work_id = g.id`
	}
	tail := w.Bind(` ORDER BY `+order+` DESC, g.id DESC LIMIT ?`, limit)
	return database.Rows[RankedRow](ctx, r.pool,
		`SELECT g.id, COALESCE(g.creator_user_id, 0) AS owner_id, `+value+` AS value FROM `+from+w.SQL()+tail, w.Args()...)
}
