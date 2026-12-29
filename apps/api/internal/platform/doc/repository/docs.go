package repository

import (
	"context"
	"errors"
	"slices"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/doc/repository/sqlcgen"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound        = errors.New("doc: not found")
	ErrSlugTaken       = errors.New("doc: slug already in use")
	ErrUnknownCategory = errors.New("doc: no doc_category row with that slug")
)

type DocRow = sqlcgen.GetDocRow

// A list leaves the body behind.
const summaryColumns = `a.id, a.slug, a.title, a.description, a.banner_image_hash, a.is_pin, a.view, a.sort_order,
	a.published_time, a.edited_time, a.author_id, c.slug AS category_slug, '' AS content_markdown`

type DocSort int

const (
	DocSortPosition DocSort = iota
	DocSortPublished
	DocSortViews
)

type DocPos struct {
	Int  int64
	Time time.Time
	ID   int
}

type DocKeysetQuery struct {
	Sort     DocSort
	Category string
	Pinned   *bool
	After    *DocPos
	Limit    int
}

type DocRepository struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewDocRepository(pool *pgxpool.Pool) *DocRepository {
	return &DocRepository{pool: pool, q: sqlcgen.New(pool)}
}

// FindKeyset reads one row past Limit so the caller can tell whether a next
// page exists.
func (r *DocRepository) FindKeyset(ctx context.Context, q DocKeysetQuery) ([]DocRow, error) {
	var w database.Where
	if q.Category != "" {
		w.And(`c.slug = ?`, q.Category)
	}
	if q.Pinned != nil {
		w.And(`a.is_pin = ?`, *q.Pinned)
	}
	var order string
	switch q.Sort {
	case DocSortPublished:
		if q.After != nil {
			w.And(`(a.published_time, a.id) < (?, ?)`, q.After.Time, q.After.ID)
		}
		order = `a.published_time DESC, a.id DESC`
	case DocSortViews:
		if q.After != nil {
			w.And(`(a.view, a.id) < (?, ?)`, q.After.Int, q.After.ID)
		}
		order = `a.view DESC, a.id DESC`
	default:
		if q.After != nil {
			w.And(`(a.sort_order, a.id) > (?, ?)`, q.After.Int, q.After.ID)
		}
		order = `a.sort_order ASC, a.id ASC`
	}
	page := w.Bind(` ORDER BY `+order+` LIMIT ?`, q.Limit+1)
	return database.Rows[DocRow](ctx, r.pool,
		`SELECT `+summaryColumns+` FROM doc_article a JOIN doc_category c ON c.id = a.category_id`+w.SQL()+page, w.Args()...)
}

func found(row DocRow, err error) (*DocRow, error) {
	if database.NoRows(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *DocRepository) FindBySlug(ctx context.Context, slug string) (*DocRow, error) {
	row, err := r.q.GetDocBySlug(ctx, slug)
	return found(DocRow(row), err)
}

func (r *DocRepository) FindByID(ctx context.Context, id int) (*DocRow, error) {
	return found(r.q.GetDoc(ctx, id))
}

// CountView answers 0 for a doc that is gone.
func (r *DocRepository) CountView(ctx context.Context, id int) (int, error) {
	view, err := r.q.CountView(ctx, id)
	if database.NoRows(err) {
		return 0, nil
	}
	return view, err
}

func categoryID(ctx context.Context, q *sqlcgen.Queries, slug string) (int, error) {
	id, err := q.GetCategoryID(ctx, slug)
	if database.NoRows(err) {
		return 0, ErrUnknownCategory
	}
	return id, err
}

type DocWrite struct {
	Slug            string
	Title           string
	Description     string
	Category        string
	BannerImageHash string
	IsPin           bool
	ContentMarkdown string
	AuthorID        int
}

func (r *DocRepository) Create(ctx context.Context, w DocWrite) (int, error) {
	catID, err := categoryID(ctx, r.q, w.Category)
	if err != nil {
		return 0, err
	}
	id, err := r.q.CreateDoc(ctx, sqlcgen.CreateDocParams{
		Title: w.Title, Slug: w.Slug, Path: "/doc/" + w.Slug, Description: w.Description,
		BannerImageHash: w.BannerImageHash, IsPin: w.IsPin, ContentMarkdown: w.ContentMarkdown,
		CategoryID: catID, AuthorID: w.AuthorID,
	})
	return id, slugTaken(err)
}

type DocChanges struct {
	Slug            *string
	Title           *string
	Description     *string
	Category        *string
	BannerImageHash *string
	IsPin           *bool
	ContentMarkdown *string
}

// Update applies the changes; a missing doc is left for the caller's reread to
// report. edited_time moves only when something other than the pin flag takes
// a new value.
func (r *DocRepository) Update(ctx context.Context, id int, ch DocChanges) error {
	err := database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, err := q.LockDoc(ctx, id)
		if database.NoRows(err) {
			return nil
		}
		if err != nil {
			return err
		}
		updates := map[string]any{}
		setText := func(col string, next *string, stored string) {
			if next != nil && *next != stored {
				updates[col] = *next
			}
		}
		setText("title", ch.Title, cur.Title)
		setText("description", ch.Description, cur.Description)
		setText("banner_image_hash", ch.BannerImageHash, cur.BannerImageHash)
		setText("content_markdown", ch.ContentMarkdown, cur.ContentMarkdown)
		if ch.Slug != nil && *ch.Slug != cur.Slug {
			updates["slug"] = *ch.Slug
			updates["path"] = "/doc/" + *ch.Slug
		}
		if ch.Category != nil && *ch.Category != cur.CategorySlug {
			catID, err := categoryID(ctx, q, *ch.Category)
			if err != nil {
				return err
			}
			updates["category_id"] = catID
		}
		if len(updates) > 0 {
			updates["edited_time"] = database.Now
		}
		if ch.IsPin != nil && *ch.IsPin != cur.IsPin {
			updates["is_pin"] = *ch.IsPin
		}
		if len(updates) == 0 {
			return nil
		}
		updates["updated"] = database.Now
		_, err = database.UpdateColumns(ctx, tx, `doc_article`, id, updates)
		return err
	})
	return slugTaken(err)
}

func (r *DocRepository) Delete(ctx context.Context, id int) (bool, error) {
	n, err := r.q.DeleteDoc(ctx, id)
	return n > 0, err
}

type ReorderResult struct {
	UnknownAt  int
	TotalCount int
}

// Reorder writes positions 0…n-1 in the given order. The list must name every
// doc exactly once: UnknownAt is the index of the first id that is not a doc
// (-1 when all are), and TotalCount is how many docs exist, so the caller can
// tell a stale list from an applied one. Nothing is written unless both hold.
func (r *DocRepository) Reorder(ctx context.Context, ids []int) (ReorderResult, bool, error) {
	res := ReorderResult{UnknownAt: -1}
	applied := false
	err := database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		existing, err := q.LockDocIDs(ctx)
		if err != nil {
			return err
		}
		res.TotalCount = len(existing)
		for i, id := range ids {
			if _, ok := slices.BinarySearch(existing, id); !ok {
				res.UnknownAt = i
				return nil
			}
		}
		if len(ids) != len(existing) {
			return nil
		}
		for pos, id := range ids {
			if err := q.MoveDoc(ctx, sqlcgen.MoveDocParams{SortOrder: pos, ID: id}); err != nil {
				return err
			}
		}
		applied = true
		return nil
	})
	return res, applied, err
}

func slugTaken(err error) error {
	if database.IsUniqueViolation(err) {
		return ErrSlugTaken
	}
	return err
}
