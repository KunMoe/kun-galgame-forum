package repository

import (
	"context"
	"fmt"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/topic/access"
	"kun-galgame-api/internal/platform/topic/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TopicListRepository struct {
	pool *pgxpool.Pool
}

func NewTopicListRepository(pool *pgxpool.Pool) *TopicListRepository {
	return &TopicListRepository{pool: pool}
}

const view1dExpr = "COALESCE((SELECT SUM(d.count) FROM topic_view_daily d " +
	"WHERE d.entity_id = topic.id AND d.day = CURRENT_DATE), 0)"

type TopicKeysetRow struct {
	ID               int
	Title            string
	View             int
	Status           int
	IsNSFW           bool
	LikeCount        int
	ReplyCount       int
	CommentCount     int
	BestAnswerID     *int
	StatusUpdateTime time.Time
	Created          time.Time
	UpvoteTime       *time.Time
	Edited           *time.Time
	CoverImages      model.ImageTokens
	UserID           int
	Category         string
	FavoriteCount    int
	UpvoteCount      int
	AISummary        *string
	SortInt          int64
	SortTime         time.Time
}

type KeysetPos struct {
	ID       int
	SortInt  int64
	SortTime time.Time
	TimeSort bool
}

type KeysetQuery struct {
	SortKey       string
	Direction     string
	Category      string
	Section       string
	HideSections  bool
	IncludeNSFW   bool
	Authenticated bool
	Limit         int
	Pos           *KeysetPos
}

func keysetExpr(sortKey string) (string, bool, error) {
	switch sortKey {
	case "view_1d":
		return view1dExpr, false, nil
	case "status_update_time", "created":
		return "topic." + sortKey, true, nil
	case "view", "view_7d", "view_30d", "like_count", "favorite_count", "upvote_count":
		return "topic." + sortKey, false, nil
	default:
		return "", false, fmt.Errorf("unknown topic sort key %q", sortKey)
	}
}

func (r *TopicListRepository) FindKeyset(ctx context.Context, q KeysetQuery) ([]TopicKeysetRow, error) {
	dir := q.Direction
	if dir != "asc" && dir != "desc" {
		return nil, fmt.Errorf("unsupported sort direction %q", dir)
	}
	expr, timeSort, err := keysetExpr(q.SortKey)
	if err != nil {
		return nil, err
	}
	by := SortBy{Int: expr}
	if timeSort {
		by = SortBy{Time: expr}
	}
	var w database.Where
	w.And(`topic.status != 1`)
	w.And(access.SharedListPredicate("topic", q.Authenticated))
	if !q.IncludeNSFW {
		w.And(`topic.is_nsfw = false`)
	}
	if q.Category != "" {
		w.And(`topic.category = ?`, q.Category)
	}
	if q.Section != "" {
		w.And(`topic.id IN (SELECT tsr.topic_id FROM topic_section_relation tsr
			JOIN topic_section ts ON ts.id = tsr.topic_section_id WHERE ts.name = ?)`, q.Section)
	}
	if q.HideSections {
		w.And(`NOT EXISTS (SELECT 1 FROM topic_section_relation tsr
			JOIN topic_section ts ON ts.id = tsr.topic_section_id WHERE tsr.topic_id = topic.id AND ts.hidden_from_feeds)`)
	}
	if q.Pos != nil {
		cmp := `<`
		if dir == "asc" {
			cmp = `>`
		}
		if timeSort {
			w.And(`(`+expr+`, topic.id) `+cmp+` (?, ?)`, q.Pos.SortTime, q.Pos.ID)
		} else {
			w.And(`((`+expr+`)::bigint, topic.id) `+cmp+` (?, ?)`, q.Pos.SortInt, q.Pos.ID)
		}
	}
	tail := w.Bind(` ORDER BY `+expr+` `+dir+`, topic.id `+dir+` LIMIT ?`, q.Limit+1)
	return database.Rows[TopicKeysetRow](ctx, r.pool, `SELECT `+RowColumns(`topic`, by)+` FROM topic`+w.SQL()+tail, w.Args()...)
}
