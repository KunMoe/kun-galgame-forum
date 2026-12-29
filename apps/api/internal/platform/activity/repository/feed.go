package repository

import (
	"context"
	"fmt"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/topic/access"
)

type FeedRow struct {
	RowID    int64
	TypeStr  string
	SourceID int
	UserID   int
	WorkID   int
	Content  string
	Link     string
	Created  time.Time
	Bumped   time.Time
}

type FeedQuery struct {
	Types              []string
	TopicSections      string
	IncludeNSFW        bool
	IncludeUnresourced bool
	Authenticated      bool
	Limit              int
	After              *FeedPos
}

type FeedPos struct {
	Created  time.Time
	TypeStr  string
	SourceID int
}

type TopicFeedQuery struct {
	TopicSections string
	IncludeNSFW   bool
	Authenticated bool
	Limit         int
	After         *TopicFeedPos
}

type TopicFeedPos struct {
	Bumped time.Time
	ID     int
}

const helpSections = "EXISTS (SELECT 1 FROM topic_section_relation tsr " +
	"JOIN topic_section ts ON ts.id = tsr.topic_section_id " +
	"WHERE tsr.topic_id = %s AND ts.hidden_from_feeds)"

func sectionCond(mode, topicCol string, onlyTopicCreation bool) string {
	in := fmt.Sprintf(helpSections, topicCol)
	var cond string
	switch mode {
	case "help":
		cond = in
	case "normal":
		cond = "NOT " + in
	default:
		return ""
	}
	if onlyTopicCreation {
		return "(fa.type <> 'TOPIC_CREATION' OR " + cond + ")"
	}
	return cond
}

// Quiz creations and the comments on a resource, rating or quiz are written
// with work_id = 0, so their work is reached through the subject. No '?' may
// appear here: database.Where binds every one as a placeholder, so migration
// 209's (?:[?&#/]|$), first copied in, would have eaten the cursor arguments.
const workRendered = `NOT EXISTS (
	SELECT 1 FROM galgame g JOIN (
		SELECT fa.work_id
		UNION ALL
		SELECT r.work_id FROM galgame_resource r
		WHERE fa.type = 'GALGAME_RESOURCE_COMMENT_CREATION'
			AND r.id = substring(fa.link FROM '^/galgame/resource/([0-9]{1,18})([^0-9]|$)')::bigint
		UNION ALL
		SELECT rt.work_id FROM galgame_rating rt
		WHERE fa.type = 'GALGAME_RATING_COMMENT_CREATION'
			AND rt.id = substring(fa.link FROM '^/galgame-rating/([0-9]{1,18})([^0-9]|$)')::bigint
		UNION ALL
		SELECT gg.work_id FROM galgame_quiz_galgame gg
		WHERE gg.quiz_id = CASE fa.type
			WHEN 'GALGAME_QUIZ_CREATION' THEN fa.source_id
			WHEN 'GALGAME_QUIZ_COMMENT_CREATION' THEN substring(fa.link FROM '^/galgame-quiz/([0-9]{1,18})([^0-9]|$)')::bigint
		END
	) subject (work_id) ON g.id = subject.work_id
	WHERE NOT g.catalog_rendered)`

const feedColumns = `fa.id AS row_id, fa.type AS type_str, fa.source_id, fa.user_id, fa.work_id, fa.content, fa.link, fa.created`

func (r *ActivityRepository) FeedPage(ctx context.Context, q FeedQuery) ([]FeedRow, error) {
	var w database.Where
	w.And(`fa.type = ANY(?::text[])`, q.Types)
	w.And(access.SharedListPredicate("fa", q.Authenticated))
	w.And(workRendered)
	if !q.IncludeNSFW {
		w.And(`NOT fa.is_nsfw`)
	}
	if !q.IncludeUnresourced {
		w.And(`fa.type <> 'GALGAME_CREATION' OR EXISTS (SELECT 1 FROM galgame_resource gr WHERE gr.work_id = fa.work_id)`)
	}
	if c := sectionCond(q.TopicSections, "fa.source_id", true); c != "" {
		w.And(c)
	}
	if q.After != nil {
		w.And(`(fa.created, fa.type, fa.source_id) < (?, ?, ?)`, q.After.Created, q.After.TypeStr, q.After.SourceID)
	}
	page := w.Bind(` ORDER BY fa.created DESC, fa.type DESC, fa.source_id DESC LIMIT ?`, q.Limit)
	return database.Rows[FeedRow](ctx, r.pool, `SELECT `+feedColumns+`, fa.created AS bumped FROM feed_activity fa`+w.SQL()+page, w.Args()...)
}

func (r *ActivityRepository) TopicFeedPage(ctx context.Context, q TopicFeedQuery) ([]FeedRow, error) {
	var w database.Where
	w.And(`t.status = 0`)
	w.And(access.SharedListPredicate("t", q.Authenticated))
	if !q.IncludeNSFW {
		w.And(`NOT t.is_nsfw`)
	}
	if c := sectionCond(q.TopicSections, "t.id", false); c != "" {
		w.And(c)
	}
	if q.After != nil {
		w.And(`(t.status_update_time, t.id) < (?, ?)`, q.After.Bumped, q.After.ID)
	}
	page := w.Bind(` ORDER BY t.status_update_time DESC, t.id DESC LIMIT ?`, q.Limit)
	return database.Rows[FeedRow](ctx, r.pool, `SELECT `+feedColumns+`, t.status_update_time AS bumped
		FROM topic t JOIN feed_activity fa ON fa.type = 'TOPIC_CREATION' AND fa.source_id = t.id`+w.SQL()+page, w.Args()...)
}

func (r *ActivityRepository) UnrenderedRowIDs(ctx context.Context, ids []int64) (map[int64]bool, error) {
	out := make(map[int64]bool)
	if len(ids) == 0 {
		return out, nil
	}
	hidden, err := database.Column[int64](ctx, r.pool, `SELECT fa.id FROM feed_activity fa WHERE fa.id = ANY($1::bigint[]) AND NOT `+workRendered, ids)
	for _, id := range hidden {
		out[id] = true
	}
	return out, err
}
