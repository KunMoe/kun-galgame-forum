package repository

import (
	"strconv"
	"strings"

	galgameModel "kun-galgame-api/internal/platform/galgame/model"
	galgameRepo "kun-galgame-api/internal/platform/galgame/repository"
	"kun-galgame-api/internal/platform/topic/access"
	topicRepo "kun-galgame-api/internal/platform/topic/repository"
)

type RankedRow struct {
	ID    int     `gorm:"column:id"`
	Value float64 `gorm:"column:value"`
	Owner int     `gorm:"column:owner_id"`
}

var listedTopic = "t.status != 1 AND " + access.SharedListPredicate("t", false)

var topicRankingColumns = map[string]string{
	"views":     "view",
	"replies":   "reply_count",
	"comments":  "comment_count",
	"likes":     "like_count",
	"upvotes":   "upvote_count",
	"favorites": "favorite_count",
}

const topicRowColumns = `t.id, t.title, t.view, t.status, t.is_nsfw, t.like_count, t.reply_count,
	t.comment_count, t.best_answer_id, t.status_update_time, t.created, t.upvote_time, t.edited,
	t.cover_images, t.user_id, t.category, t.favorite_count, t.upvote_count, t.ai_summary`

func (r *RankingRepository) TopTopics(key string, includeNSFW bool, limit int) ([]topicRepo.TopicKeysetRow, error) {
	col := topicRankingColumns[key]
	q := r.db.Table("topic t").
		Select(topicRowColumns + ", t." + col + " AS sort_int").
		Where(listedTopic)
	if !includeNSFW {
		q = q.Where("t.is_nsfw = false")
	}
	var rows []topicRepo.TopicKeysetRow
	err := q.Order("t." + col + " DESC, t.id DESC").Limit(limit).Find(&rows).Error
	return rows, err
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

func (r *RankingRepository) TopUsers(key string, limit int) ([]RankedRow, error) {
	var rows []RankedRow
	err := r.db.Raw(`SELECT id, value FROM (`+userRankingQueries[key]+`) ranked
		ORDER BY value DESC, id DESC LIMIT ?`, limit).Scan(&rows).Error
	return rows, err
}

var workRankingColumns = map[string]string{
	"views":     "view",
	"likes":     "like_count",
	"favorites": "favorite_count",
	"resources": "resource_count",
}

func (r *RankingRepository) TopWorks(key string, includeNSFW, includeResourceless, includeAllOriginalLanguages bool, limit int, exclude []int) ([]RankedRow, error) {
	q := r.db.Table("galgame g").Where("g.published AND g.catalog_rendered")
	// NOT IN (SELECT unnest) on purpose; see the same filter in galgame's list_repo.go.
	if len(exclude) > 0 {
		q = q.Where("g.id NOT IN (SELECT unnest(?::int[]))", intArrayLiteral(exclude))
	}
	if !includeAllOriginalLanguages {
		q = q.Where(galgameModel.JaZhOriginalSQL)
	}
	if !includeNSFW {
		q = q.Where("g.content_limit = 'sfw'")
	}
	if !includeResourceless {
		q = q.Where("EXISTS (SELECT 1 FROM galgame_resource gr WHERE gr.work_id = g.id)")
	}
	var rows []RankedRow
	if key == "rating" {
		mean := galgameRepo.CachedRatingPriorMean(r.db)
		c := strconv.FormatFloat(rankingBayesianPriorC, 'f', -1, 64)
		m := strconv.FormatFloat(mean, 'f', 6, 64)
		bayes := "(" + c + " * " + m + " + rt.rsum) / (" + c + " + rt.rcnt)"
		err := q.Joins("JOIN (SELECT work_id, SUM(overall) AS rsum, COUNT(*) AS rcnt FROM galgame_rating GROUP BY work_id) rt ON rt.work_id = g.id").
			Select("g.id, COALESCE(g.creator_user_id, 0) AS owner_id, ROUND((" + bayes + ")::numeric, 2) AS value").
			Order(bayes + " DESC, g.id DESC").Limit(limit).Scan(&rows).Error
		return rows, err
	}
	col := workRankingColumns[key]
	err := q.Select("g.id, COALESCE(g.creator_user_id, 0) AS owner_id, g." + col + " AS value").
		Order("g." + col + " DESC, g.id DESC").Limit(limit).Scan(&rows).Error
	return rows, err
}

func intArrayLiteral(ids []int) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.Itoa(id)
	}
	return "{" + strings.Join(parts, ",") + "}"
}
