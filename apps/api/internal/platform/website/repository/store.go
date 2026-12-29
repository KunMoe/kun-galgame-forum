package repository

import (
	"context"
	"errors"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/website/model"
	"kun-galgame-api/internal/platform/website/repository/sqlcgen"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("website: row not found")

type Store struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: sqlcgen.New(pool)}
}

func (s *Store) Ready() bool {
	return s != nil && s.pool != nil
}

func one[T any](row T, err error) (*T, error) {
	if database.NoRows(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func touched(n int64, err error) error {
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}

type WebsiteRow struct {
	model.GalgameWebsite
	Score int
}

const scoreColumn = `COALESCE((SELECT SUM(t.level) FROM galgame_website_tag_relation r
	JOIN galgame_website_tag t ON t.id = r.galgame_website_tag_id
	WHERE r.galgame_website_id = w.id), 0) AS score`

type WebsiteFilter struct {
	IncludeNSFW bool
	CategoryID  *int
	TagID       *int
}

type TimePos struct {
	Created time.Time
	ID      int
}

func (f WebsiteFilter) where() (w database.Where) {
	if !f.IncludeNSFW {
		w.And(`w.age_limit = 'all'`)
	}
	if f.CategoryID != nil {
		w.And(`w.category_id = ?`, *f.CategoryID)
	}
	if f.TagID != nil {
		w.And(`EXISTS (SELECT 1 FROM galgame_website_tag_relation r
			WHERE r.galgame_website_id = w.id AND r.galgame_website_tag_id = ?)`, *f.TagID)
	}
	return w
}

func (s *Store) websites(ctx context.Context, w database.Where, tail string) ([]WebsiteRow, error) {
	return database.Rows[WebsiteRow](ctx, s.pool, `SELECT `+database.Columns[model.GalgameWebsite](`w`)+`, `+scoreColumn+
		` FROM galgame_website w`+w.SQL()+tail, w.Args()...)
}

func (s *Store) ListWebsites(ctx context.Context, f WebsiteFilter, pos *TimePos, limit int) ([]WebsiteRow, error) {
	w := f.where()
	if pos != nil {
		w.And(`(w.created, w.id) < (?, ?)`, pos.Created, pos.ID)
	}
	return s.websites(ctx, w, w.Bind(` ORDER BY w.created DESC, w.id DESC LIMIT ?`, limit))
}

func (s *Store) CountWebsites(ctx context.Context, f WebsiteFilter) (int, error) {
	w := f.where()
	return database.Value[int](ctx, s.pool, `SELECT COUNT(*) FROM galgame_website w`+w.SQL(), w.Args()...)
}

func (s *Store) websiteWhere(ctx context.Context, cond string, arg any) (*WebsiteRow, error) {
	var w database.Where
	w.And(cond, arg)
	rows, err := s.websites(ctx, w, ``)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	return &rows[0], nil
}

func (s *Store) FindWebsiteByHost(ctx context.Context, host string) (*WebsiteRow, error) {
	return s.websiteWhere(ctx, `w.url = ?`, host)
}

func (s *Store) FindWebsite(ctx context.Context, id int) (*WebsiteRow, error) {
	return s.websiteWhere(ctx, `w.id = ?`, id)
}

func (s *Store) IncrementView(ctx context.Context, id int) error {
	return s.q.BumpView(ctx, id)
}

func (s *Store) WebsiteTagIDs(ctx context.Context, websiteID int) ([]int, error) {
	return s.q.ListWebsiteTagIDs(ctx, websiteID)
}

func (s *Store) WebsiteTags(ctx context.Context, websiteID int) ([]model.GalgameWebsiteTag, error) {
	return s.q.ListWebsiteTags(ctx, websiteID)
}

type Engagement = sqlcgen.GetEngagementRow

func (s *Store) Engagement(ctx context.Context, websiteID, userID int) (*Engagement, error) {
	return one(s.q.GetEngagement(ctx, sqlcgen.GetEngagementParams{UserID: userID, WebsiteID: websiteID}))
}

type Slot string

const (
	SlotLike     Slot = "like"
	SlotFavorite Slot = "favorite"
)

func (sl Slot) tables() (rows, counter string) {
	if sl == SlotLike {
		return "galgame_website_like", "like_count"
	}
	return "galgame_website_favorite", "favorite_count"
}

// SetSlot is idempotent: the counter moves only when a row was really inserted
// or deleted, so a replayed PUT or a DELETE of nothing leaves it alone.
func (s *Store) SetSlot(ctx context.Context, slot Slot, websiteID, userID int, on bool) error {
	rows, counter := slot.tables()
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		sql, delta := `DELETE FROM `+rows+` WHERE user_id = $1 AND website_id = $2`, -1
		if on {
			sql, delta = `INSERT INTO `+rows+` (user_id, website_id, created, updated) VALUES ($1, $2, now(), now())
				ON CONFLICT (user_id, website_id) DO NOTHING`, 1
		}
		n, err := database.Exec(ctx, tx, sql, userID, websiteID)
		if err != nil || n == 0 {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE galgame_website SET `+counter+` = `+counter+` + $1 WHERE id = $2`, delta, websiteID)
		return err
	})
}

type Conflict struct {
	Host  bool
	Title bool
}

func (s *Store) WebsiteConflict(ctx context.Context, host, title string, excludeID int) (Conflict, error) {
	rows, err := s.q.ListConflicts(ctx, sqlcgen.ListConflictsParams{Host: host, Title: title, ExcludeID: excludeID})
	var c Conflict
	for _, r := range rows {
		c.Host = c.Host || r.URL == host
		c.Title = c.Title || r.Name == title
	}
	return c, err
}

func replaceTags(ctx context.Context, q *sqlcgen.Queries, websiteID int, tagIDs []int) error {
	if err := q.DeleteTagRelations(ctx, websiteID); err != nil || len(tagIDs) == 0 {
		return err
	}
	return q.AddTagRelations(ctx, sqlcgen.AddTagRelationsParams{WebsiteID: websiteID, TagIds: tagIDs})
}

// CreateWebsite fills row with what was stored.
func (s *Store) CreateWebsite(ctx context.Context, row *model.GalgameWebsite, tagIDs []int) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		stored, err := q.CreateWebsite(ctx, sqlcgen.CreateWebsiteParams{
			Name: row.Name, URL: row.URL, CreateTime: row.CreateTime, Description: row.Description,
			Icon: row.Icon, IconImageHash: row.IconImageHash, Language: row.Language, AgeLimit: row.AgeLimit,
			Status: row.Status, Domain: row.Domain, CategoryID: row.CategoryID, UserID: row.UserID,
		})
		if err != nil {
			return err
		}
		*row = stored
		return replaceTags(ctx, q, row.ID, tagIDs)
	})
}

// PatchWebsite writes fields and, when tagIDs is non-nil, replaces the tag set.
func (s *Store) PatchWebsite(ctx context.Context, id int, fields map[string]any, tagIDs []int) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		oldHost, err := q.LockHost(ctx, id)
		if database.NoRows(err) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		fields["updated"] = database.Now
		if _, err := database.UpdateColumns(ctx, tx, `galgame_website`, id, fields); err != nil {
			return err
		}
		if newHost, ok := fields["url"].(string); ok && newHost != oldHost {
			if err := rewriteHostLinks(ctx, q, oldHost, newHost); err != nil {
				return err
			}
		}
		if tagIDs == nil {
			return nil
		}
		return replaceTags(ctx, q, id, tagIDs)
	})
}

// Feed cards and notifications store a website page link by host at write
// time; three renames left 8 feed cards and 5 notifications pointing at pages
// that no longer existed (fixed by migration 176).
func rewriteHostLinks(ctx context.Context, q *sqlcgen.Queries, oldHost, newHost string) error {
	oldPath, newPath := "/website/"+oldHost, "/website/"+newHost
	move := sqlcgen.MoveFeedLinksParams{NewPath: newPath, RestAt: len(oldPath) + 1, OldPath: oldPath}
	if err := q.MoveFeedLinks(ctx, move); err != nil {
		return err
	}
	return q.MoveMessageLinks(ctx, sqlcgen.MoveMessageLinksParams(move))
}

func (s *Store) DeleteWebsite(ctx context.Context, id int) error {
	return touched(s.q.DeleteWebsite(ctx, id))
}

func (s *Store) ExistingCategory(ctx context.Context, id int) (bool, error) {
	return s.q.HasCategory(ctx, id)
}

func (s *Store) TagsByIDs(ctx context.Context, ids []int) ([]model.GalgameWebsiteTag, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return s.q.ListTagsByIDs(ctx, ids)
}

func (s *Store) GroupsByIDs(ctx context.Context, ids []int) ([]model.GalgameWebsiteTagGroup, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return s.q.ListGroupsByIDs(ctx, ids)
}

func (s *Store) CategoriesByIDs(ctx context.Context, ids []int) (map[int]model.GalgameWebsiteCategory, error) {
	out := map[int]model.GalgameWebsiteCategory{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.q.ListCategoriesByIDs(ctx, ids)
	for _, c := range rows {
		out[c.ID] = c
	}
	return out, err
}
