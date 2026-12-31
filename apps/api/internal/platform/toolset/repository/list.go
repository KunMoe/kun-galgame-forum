package repository

import (
	"context"
	"strings"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/toolset/model"
	"kun-galgame-api/internal/platform/toolset/repository/sqlcgen"

	"github.com/jackc/pgx/v5"
)

type ListFilter struct {
	Type        string
	Language    string
	Platform    string
	Version     string
	Q           string
	UserID      int
	FavoritedBy int
	AuthorIDs   []int
}

type SortSpec struct {
	Column string
	Desc   bool
}

func (f ListFilter) where() (w database.Where) {
	for column, value := range map[string]string{`type`: f.Type, `language`: f.Language, `platform`: f.Platform, `version`: f.Version} {
		if value != "" {
			w.And(`t.`+column+` = ?`, value)
		}
	}
	if f.UserID > 0 {
		w.And(`t.user_id = ?`, f.UserID)
	}
	if f.FavoritedBy > 0 {
		w.And(`t.id IN (SELECT toolset_id FROM galgame_toolset_favorite WHERE user_id = ?)`, f.FavoritedBy)
	}
	if kw := strings.TrimSpace(f.Q); kw != "" {
		w.And(`t.name ILIKE ? ESCAPE '\'`, "%"+escapeLike(kw)+"%")
	}
	if f.AuthorIDs != nil {
		w.And(`t.user_id = ANY(?::int[])`, f.AuthorIDs)
	}
	return w
}

func (f ListFilter) none() bool { return f.AuthorIDs != nil && len(f.AuthorIDs) == 0 }

func (s *Store) DistinctAuthors(ctx context.Context, f ListFilter) ([]int, error) {
	f.AuthorIDs = nil
	w := f.where()
	return database.Column[int](ctx, s.pool, `SELECT DISTINCT t.user_id FROM galgame_toolset t`+w.SQL(), w.Args()...)
}

func (s *Store) Count(ctx context.Context, f ListFilter) (int, error) {
	if f.none() {
		return 0, nil
	}
	w := f.where()
	return database.Value[int](ctx, s.pool, `SELECT COUNT(*) FROM galgame_toolset t`+w.SQL(), w.Args()...)
}

func (s *Store) List(ctx context.Context, f ListFilter, sort SortSpec, offset, limit int) ([]model.GalgameToolset, error) {
	if f.none() {
		return nil, nil
	}
	dir := ` ASC`
	if sort.Desc {
		dir = ` DESC`
	}
	w := f.where()
	page := w.Bind(` ORDER BY t.`+sort.Column+dir+`, t.id`+dir+` LIMIT ? OFFSET ?`, limit, offset)
	return database.Rows[model.GalgameToolset](ctx, s.pool, `SELECT `+database.Columns[model.GalgameToolset](`t`)+` FROM galgame_toolset t`+w.SQL()+page, w.Args()...)
}

func (s *Store) ListFavorited(ctx context.Context, f ListFilter, offset, limit int) ([]model.GalgameToolset, error) {
	if f.none() {
		return nil, nil
	}
	var w database.Where
	w.And(`fav.user_id = ?`, f.FavoritedBy)
	if f.AuthorIDs != nil {
		w.And(`t.user_id = ANY(?::int[])`, f.AuthorIDs)
	}
	page := w.Bind(` ORDER BY fav.created DESC, fav.id DESC LIMIT ? OFFSET ?`, limit, offset)
	return database.Rows[model.GalgameToolset](ctx, s.pool,
		`SELECT `+database.Columns[model.GalgameToolset](`t`)+` FROM galgame_toolset t JOIN galgame_toolset_favorite fav ON fav.toolset_id = t.id`+w.SQL()+page, w.Args()...)
}

func (s *Store) SetFavorite(ctx context.Context, toolsetID, userID int, on bool) (rowID int64, changed bool, err error) {
	err = s.inTx(ctx, func(q *sqlcgen.Queries, _ pgx.Tx) error {
		var ids []int64
		var err error
		delta := 1
		if on {
			ids, err = q.AddFavorite(ctx, sqlcgen.AddFavoriteParams{ToolsetID: toolsetID, UserID: userID})
		} else {
			delta = -1
			ids, err = q.RemoveFavorite(ctx, sqlcgen.RemoveFavoriteParams{ToolsetID: toolsetID, UserID: userID})
		}
		if err != nil || len(ids) == 0 {
			return err
		}
		rowID, changed = ids[0], true
		return q.AdjustFavorites(ctx, sqlcgen.AdjustFavoritesParams{Delta: delta, ID: toolsetID})
	})
	return rowID, changed, err
}

func (s *Store) Engagement(ctx context.Context, toolsetID, userID int) (count int, favorited bool, err error) {
	row, err := s.q.GetEngagement(ctx, sqlcgen.GetEngagementParams{UserID: userID, ToolsetID: toolsetID})
	return row.FavoriteCount, row.Favorited, err
}

func (s *Store) HasFavorited(ctx context.Context, toolsetID, userID int) (bool, error) {
	return s.q.HasFavorited(ctx, sqlcgen.HasFavoritedParams{ToolsetID: toolsetID, UserID: userID})
}
