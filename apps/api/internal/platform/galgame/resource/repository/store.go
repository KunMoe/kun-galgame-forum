package repository

import (
	"context"
	"errors"
	"strings"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/galgame/model"
	"kun-galgame-api/internal/platform/galgame/resource/repository/sqlcgen"
	"kun-galgame-api/pkg/sqllike"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("galgame resource: row not found")

type Store struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: sqlcgen.New(pool)}
}

func (s *Store) Ready() bool { return s != nil && s.pool != nil }

type ListFilter struct {
	Q              string
	IncludeNSFW    bool
	State          string
	WorkID         int
	CatalogWorkIDs []int
	AuthorIDs      []int
	SkipNSFW       bool
	UploaderID     int
	LikedBy        int
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

const listFrom = ` FROM galgame_resource r JOIN galgame g ON g.id = r.work_id`

func (f ListFilter) where() *database.Where {
	w := &database.Where{}
	w.And("g.published AND g.catalog_rendered")
	if !f.SkipNSFW && !f.IncludeNSFW {
		w.And("g.content_limit = 'sfw'")
	}
	switch f.State {
	case "valid":
		w.And("r.status = 0")
	case "expired":
		w.And("r.status = 1")
	}
	if f.WorkID > 0 {
		w.And("r.work_id = ?", f.WorkID)
	}
	if kw := strings.TrimSpace(f.Q); kw != "" {
		note := "r.note " + sqllike.Op(kw) + ` ? ESCAPE '\'`
		if len(f.CatalogWorkIDs) > 0 {
			w.And(note+" OR r.work_id = ANY(?::int[])", "%"+escapeLike(kw)+"%", f.CatalogWorkIDs)
		} else {
			w.And(note, "%"+escapeLike(kw)+"%")
		}
	}
	if f.AuthorIDs != nil {
		w.And("r.user_id = ANY(?::int[])", f.AuthorIDs)
	}
	if f.UploaderID > 0 {
		w.And("r.user_id = ?", f.UploaderID)
	}
	if f.LikedBy > 0 {
		w.And("EXISTS (SELECT 1 FROM galgame_resource_like l WHERE l.galgame_resource_id = r.id AND l.user_id = ?)", f.LikedBy)
	}
	return w
}

// AuthorCounts is how many of the filtered resources each author has. The list
// needs the authors to leave out those whose account is gone, and the total of
// the rest; asked for apart, a search read every note once for each.
func (s *Store) AuthorCounts(ctx context.Context, f ListFilter) (map[int]int, error) {
	f.AuthorIDs = nil
	w := f.where()
	rows, err := database.Rows[struct{ UserID, N int }](ctx, s.pool,
		"SELECT r.user_id, count(*) AS n"+listFrom+w.SQL()+" GROUP BY r.user_id", w.Args()...)
	counts := make(map[int]int, len(rows))
	for _, row := range rows {
		counts[row.UserID] = row.N
	}
	return counts, err
}

func (s *Store) List(ctx context.Context, f ListFilter, sort string, offset, limit int) ([]model.GalgameResource, error) {
	if f.AuthorIDs != nil && len(f.AuthorIDs) == 0 {
		return nil, nil
	}
	w := f.where()
	where, order := w.SQL(), "r.created DESC, r.id DESC"
	switch sort {
	case "created_asc":
		order = "r.created ASC, r.id ASC"
	case "work":
		order = "r.status ASC, r.created DESC, r.id DESC"
	case "download_desc":
		order = "r.download DESC, r.id DESC"
	case "relevance":
		order = w.Bind("CASE WHEN r.work_id = ANY(?::int[]) THEN 1 ELSE 0 END DESC, r.created DESC, r.id DESC", f.CatalogWorkIDs)
	}
	page := w.Bind(" LIMIT ? OFFSET ?", limit, offset)
	return database.Rows[model.GalgameResource](ctx, s.pool,
		"SELECT "+database.Columns[model.GalgameResource]("r")+listFrom+where+" ORDER BY "+order+page, w.Args()...)
}

func (s *Store) Find(ctx context.Context, id int) (*model.GalgameResource, error) {
	row, err := s.q.GetResource(ctx, id)
	if database.NoRows(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (s *Store) FindMany(ctx context.Context, ids []int) ([]model.GalgameResource, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return s.q.ListResources(ctx, ids)
}

// found turns an update that matched nothing into ErrNotFound.
func found(n int64, err error) error {
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}

func (s *Store) IncrementView(ctx context.Context, id int) error {
	return found(s.q.BumpView(ctx, id))
}

func (s *Store) IncrementDownload(ctx context.Context, id int) error {
	return found(s.q.BumpDownload(ctx, id))
}

func (s *Store) ProviderNames(ctx context.Context, ids []int) (map[int][]string, error) {
	out := map[int][]string{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.q.ListProviderNames(ctx, ids)
	for _, r := range rows {
		out[r.ID] = r.ProviderName
	}
	return out, err
}

func (s *Store) LinkRows(ctx context.Context, resourceID int) ([]model.GalgameResourceLink, error) {
	return s.q.ListLinks(ctx, resourceID)
}

func (s *Store) Links(ctx context.Context, resourceID int) ([]string, error) {
	rows, err := s.LinkRows(ctx, resourceID)
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.URL
	}
	return out, err
}

func (s *Store) LikedSet(ctx context.Context, userID int, ids []int) (map[int]bool, error) {
	out := map[int]bool{}
	if userID == 0 || len(ids) == 0 {
		return out, nil
	}
	liked, err := s.q.ListLiked(ctx, sqlcgen.ListLikedParams{UserID: userID, Ids: ids})
	for _, id := range liked {
		out[id] = true
	}
	return out, err
}

func (s *Store) HasLiked(ctx context.Context, resourceID, userID int) (bool, error) {
	liked, err := s.LikedSet(ctx, userID, []int{resourceID})
	return liked[resourceID], err
}

func (s *Store) LikeCount(ctx context.Context, resourceID int) (int, error) {
	n, err := s.q.GetLikeCount(ctx, resourceID)
	if database.NoRows(err) {
		return 0, nil
	}
	return n, err
}

type Relocation = sqlcgen.GetRelocationRow

func (s *Store) Relocation(ctx context.Context, resourceID int) (Relocation, bool, error) {
	row, err := s.q.GetRelocation(ctx, resourceID)
	if database.NoRows(err) {
		return Relocation{}, false, nil
	}
	return row, err == nil, err
}
