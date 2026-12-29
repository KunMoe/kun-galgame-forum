package repository

import (
	"context"
	"errors"
	"slices"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/friendlink/repository/sqlcgen"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("friend link: not found")

// Categories is the display order of the friend-link shelves.
var Categories = []string{"official", "galgame", "others"}

const categoryRank = `array_position(ARRAY['official','galgame','others']::text[], category::text)`

type LinkRow = sqlcgen.GetLinkRow

type LinkPos struct {
	Rank      int
	SortOrder int
	ID        int
}

type FriendLinkRepository struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewFriendLinkRepository(pool *pgxpool.Pool) *FriendLinkRepository {
	return &FriendLinkRepository{pool: pool, q: sqlcgen.New(pool)}
}

func (r *FriendLinkRepository) ListKeyset(ctx context.Context, category string, after *LinkPos, limit int) ([]LinkRow, error) {
	var w database.Where
	if category != "" {
		w.And(`category = ?`, category)
	}
	if after != nil {
		w.And(`(`+categoryRank+`, sort_order, id) > (?, ?, ?)`, after.Rank, after.SortOrder, after.ID)
	}
	page := w.Bind(` ORDER BY rank ASC, sort_order ASC, id ASC LIMIT ?`, limit+1)
	return database.Rows[LinkRow](ctx, r.pool, `SELECT id, category, `+categoryRank+` AS rank,
		name, link, description, banner_image_hash, status, sort_order FROM friend_link`+w.SQL()+page, w.Args()...)
}

func (r *FriendLinkRepository) FindRow(ctx context.Context, id int) (*LinkRow, error) {
	row, err := r.q.GetLink(ctx, id)
	if database.NoRows(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

type LinkWrite struct {
	Category        string
	Name            string
	Link            string
	Description     string
	BannerImageHash string
	Status          string
}

// inShelves holds the whole table: two writers that both read the last position
// of a shelf would give it out twice.
func (r *FriendLinkRepository) inShelves(ctx context.Context, fn func(pgx.Tx, *sqlcgen.Queries) error) error {
	return database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if err := q.LockLinks(ctx); err != nil {
			return err
		}
		return fn(tx, q)
	})
}

func (r *FriendLinkRepository) CreateLink(ctx context.Context, w LinkWrite) (id int, err error) {
	err = r.inShelves(ctx, func(_ pgx.Tx, q *sqlcgen.Queries) error {
		pos, err := q.NextPosition(ctx, w.Category)
		if err != nil {
			return err
		}
		id, err = q.CreateLink(ctx, sqlcgen.CreateLinkParams{
			Category: w.Category, Name: w.Name, Link: w.Link, Description: w.Description,
			BannerImageHash: w.BannerImageHash, Status: w.Status, SortOrder: pos,
		})
		return err
	})
	return id, err
}

type LinkChanges struct {
	Category        *string
	Name            *string
	Link            *string
	Description     *string
	BannerImageHash *string
	Status          *string
}

// UpdateLink moves a link that changes shelf to the end of its new shelf. A
// missing link is left for the caller's reread to report.
func (r *FriendLinkRepository) UpdateLink(ctx context.Context, id int, ch LinkChanges) error {
	return r.inShelves(ctx, func(tx pgx.Tx, q *sqlcgen.Queries) error {
		cur, err := q.GetLink(ctx, id)
		if database.NoRows(err) {
			return nil
		}
		if err != nil {
			return err
		}
		updates := map[string]any{}
		set := func(col string, next *string, stored string) {
			if next != nil && *next != stored {
				updates[col] = *next
			}
		}
		set("name", ch.Name, cur.Name)
		set("link", ch.Link, cur.Link)
		set("description", ch.Description, cur.Description)
		set("banner_image_hash", ch.BannerImageHash, cur.BannerImageHash)
		set("status", ch.Status, cur.Status)
		if ch.Category != nil && *ch.Category != cur.Category {
			pos, err := q.NextPosition(ctx, *ch.Category)
			if err != nil {
				return err
			}
			updates["category"] = *ch.Category
			updates["sort_order"] = pos
		}
		if len(updates) == 0 {
			return nil
		}
		updates["updated"] = database.Now
		_, err = database.UpdateColumns(ctx, tx, `friend_link`, id, updates)
		return err
	})
}

func (r *FriendLinkRepository) DeleteLink(ctx context.Context, id int) (bool, error) {
	n, err := r.q.DeleteLink(ctx, id)
	return n > 0, err
}

type ReorderResult struct {
	UnknownAt int
	Count     int
}

// ReorderShelf writes positions 0…n-1 on one shelf. The list must name every
// link on that shelf exactly once; nothing is written otherwise.
func (r *FriendLinkRepository) ReorderShelf(ctx context.Context, category string, ids []int) (ReorderResult, bool, error) {
	res := ReorderResult{UnknownAt: -1}
	applied := false
	err := database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		existing, err := q.LockShelf(ctx, category)
		if err != nil {
			return err
		}
		res.Count = len(existing)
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
			if err := q.MoveLink(ctx, sqlcgen.MoveLinkParams{SortOrder: pos, ID: id}); err != nil {
				return err
			}
		}
		applied = true
		return nil
	})
	return res, applied, err
}
