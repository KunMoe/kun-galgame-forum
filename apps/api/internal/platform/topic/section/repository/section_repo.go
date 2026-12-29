package repository

import (
	"context"
	"errors"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/topic/access"
	"kun-galgame-api/internal/platform/topic/section/repository/sqlcgen"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("section: not found")

type SectionRepository struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewSectionRepository(pool *pgxpool.Pool) *SectionRepository {
	return &SectionRepository{pool: pool, q: sqlcgen.New(pool)}
}

type SectionRow struct {
	sqlcgen.TopicSection
	GroupKey       string
	GroupLabel     string
	GroupPosition  int
	LegacyCategory string
	TopicCount     int64
	ViewCount      int64
}

type LatestTopicRow struct {
	ID      int
	Title   string
	Created time.Time
	UserID  int
}

// List returns every section in display order, counting the published topics
// an anonymous reader can open. legacyCategory, when set, keeps only the
// groups that map to it.
func (r *SectionRepository) List(ctx context.Context, legacyCategory string) ([]SectionRow, error) {
	var w database.Where
	if legacyCategory != "" {
		w.And(`g.legacy_category = ?`, legacyCategory)
	}
	return database.Rows[SectionRow](ctx, r.pool, `SELECT `+database.Columns[sqlcgen.TopicSection](`ts`)+`,
		g.key AS group_key, g.label AS group_label, g.position AS group_position, g.legacy_category,
		COUNT(t.id) AS topic_count, COALESCE(SUM(t.view), 0) AS view_count
		FROM topic_section ts
		JOIN topic_section_group g ON g.id = ts.group_id
		LEFT JOIN topic_section_relation tsr ON tsr.topic_section_id = ts.id
		LEFT JOIN topic t ON t.id = tsr.topic_id AND t.status != 1 AND `+access.SharedListPredicate("t", false)+
		w.SQL()+` GROUP BY ts.id, g.id ORDER BY ts.position, ts.id`, w.Args()...)
}

func (r *SectionRepository) LatestTopics(ctx context.Context, sectionID, limit int) ([]LatestTopicRow, error) {
	return database.Rows[LatestTopicRow](ctx, r.pool, `
		SELECT t.id, t.title, t.created, t.user_id
		FROM topic t
		JOIN topic_section_relation tsr ON tsr.topic_id = t.id
		WHERE tsr.topic_section_id = $1 AND t.status != 1 AND `+access.SharedListPredicate("t", false)+`
		ORDER BY t.created DESC, t.id DESC
		LIMIT $2`, sectionID, limit)
}

type SectionChange struct {
	Label       *string
	Description *string
	Icon        *string
	Color       *string
	IsArchived  *bool
	Banner      *string
	Mascots     *[]string
}

func (r *SectionRepository) UpdateSection(ctx context.Context, name string, c SectionChange) error {
	section, err := r.q.GetSection(ctx, name)
	if database.NoRows(err) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	set := map[string]any{}
	if c.Label != nil {
		set["label"] = *c.Label
	}
	if c.Description != nil {
		set["description"] = *c.Description
	}
	if c.Icon != nil {
		set["icon"] = *c.Icon
	}
	if c.Color != nil {
		set["color"] = *c.Color
	}
	if c.IsArchived != nil {
		set["is_archived"] = *c.IsArchived
	}
	if c.Banner != nil {
		set["banner_image_hash"] = *c.Banner
	}
	if c.Mascots != nil {
		set["mascot_image_hashes"] = append([]string{}, *c.Mascots...)
	}
	if len(set) == 0 {
		return nil
	}
	set["updated"] = database.Now
	_, err = database.UpdateColumns(ctx, r.pool, `topic_section`, section.ID, set)
	return err
}

func (r *SectionRepository) Reorder(ctx context.Context, names []string) error {
	return database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		for i, name := range names {
			if err := q.MoveSection(ctx, sqlcgen.MoveSectionParams{Position: i, Name: name}); err != nil {
				return err
			}
		}
		return nil
	})
}
