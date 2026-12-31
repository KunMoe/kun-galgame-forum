package repository

import (
	"context"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/website/model"
	"kun-galgame-api/internal/platform/website/repository/sqlcgen"
)

type OrderPos struct {
	SortOrder int
	ID        int
}

func after(w *database.Where, pos *OrderPos) {
	if pos != nil {
		w.And(`(x.sort_order, x.id) > (?, ?)`, pos.SortOrder, pos.ID)
	}
}

const inOrder = ` ORDER BY x.sort_order ASC, x.id ASC LIMIT ?`

type CategoryRow struct {
	model.GalgameWebsiteCategory
	WebsiteCount int
}

func (s *Store) categories(ctx context.Context, w database.Where, tail string) ([]CategoryRow, error) {
	return database.Rows[CategoryRow](ctx, s.pool, `SELECT `+database.Columns[model.GalgameWebsiteCategory](`x`)+`,
		(SELECT COUNT(*) FROM galgame_website w WHERE w.category_id = x.id) AS website_count
		FROM galgame_website_category x`+w.SQL()+tail, w.Args()...)
}

func (s *Store) ListCategories(ctx context.Context, pos *OrderPos, limit int) ([]CategoryRow, error) {
	var w database.Where
	after(&w, pos)
	return s.categories(ctx, w, w.Bind(inOrder, limit))
}

func (s *Store) category(ctx context.Context, cond string, arg any) (*CategoryRow, error) {
	var w database.Where
	w.And(cond, arg)
	rows, err := s.categories(ctx, w, ``)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	return &rows[0], nil
}

func (s *Store) FindCategoryBySlug(ctx context.Context, slug string) (*CategoryRow, error) {
	return s.category(ctx, `x.name = ?`, slug)
}

func (s *Store) FindCategory(ctx context.Context, id int) (*CategoryRow, error) {
	return s.category(ctx, `x.id = ?`, id)
}

func (s *Store) ListTagGroups(ctx context.Context, pos *OrderPos, limit int) ([]model.GalgameWebsiteTagGroup, error) {
	var w database.Where
	after(&w, pos)
	page := w.Bind(inOrder, limit)
	return database.Rows[model.GalgameWebsiteTagGroup](ctx, s.pool,
		`SELECT `+database.Columns[model.GalgameWebsiteTagGroup](`x`)+` FROM galgame_website_tag_group x`+w.SQL()+page, w.Args()...)
}

func (s *Store) FindTagGroup(ctx context.Context, id int) (*model.GalgameWebsiteTagGroup, error) {
	return one(s.q.GetTagGroup(ctx, id))
}

func (s *Store) ListTags(ctx context.Context, afterID int, limit int) ([]model.GalgameWebsiteTag, error) {
	return s.q.ListTags(ctx, sqlcgen.ListTagsParams{AfterID: afterID, PageLimit: limit})
}

func (s *Store) FindTagBySlug(ctx context.Context, slug string) (*model.GalgameWebsiteTag, error) {
	return one(s.q.GetTagBySlug(ctx, slug))
}

func (s *Store) FindTag(ctx context.Context, id int) (*model.GalgameWebsiteTag, error) {
	return one(s.q.GetTag(ctx, id))
}

// SlugTaken reports whether another row of table already uses slug; the
// vocabularies keep their URL key in the name column.
func (s *Store) SlugTaken(ctx context.Context, table, slug string, excludeID int) (bool, error) {
	return database.Value[bool](ctx, s.pool,
		`SELECT EXISTS (SELECT 1 FROM `+table+` WHERE name = $1 AND id <> $2)`, slug, excludeID)
}

type (
	NewCategory = sqlcgen.CreateCategoryParams
	NewTagGroup = sqlcgen.CreateTagGroupParams
	NewTag      = sqlcgen.CreateTagParams
)

func (s *Store) CreateCategory(ctx context.Context, c NewCategory) (model.GalgameWebsiteCategory, error) {
	return s.q.CreateCategory(ctx, c)
}

func (s *Store) CreateTagGroup(ctx context.Context, g NewTagGroup) (model.GalgameWebsiteTagGroup, error) {
	return s.q.CreateTagGroup(ctx, g)
}

func (s *Store) CreateTag(ctx context.Context, t NewTag) (model.GalgameWebsiteTag, error) {
	return s.q.CreateTag(ctx, t)
}

func (s *Store) Patch(ctx context.Context, table string, id int, fields map[string]any) error {
	fields["updated"] = database.Now
	return touched(database.UpdateColumns(ctx, s.pool, table, id, fields))
}

func (s *Store) Delete(ctx context.Context, table string, id int) error {
	return touched(database.Exec(ctx, s.pool, `DELETE FROM `+table+` WHERE id = $1`, id))
}

func (s *Store) CountCategoryWebsites(ctx context.Context, id int) (int, error) {
	return s.q.CountCategoryWebsites(ctx, id)
}
