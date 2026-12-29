package repository

import (
	"context"
	"errors"
	"log/slog"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/galgame/model"
	"kun-galgame-api/internal/platform/galgame/repository/sqlcgen"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Lists answers which works a list shows and in what order; catalog renders
// them.
type Lists struct {
	pool   *pgxpool.Pool
	q      *sqlcgen.Queries
	totals listTotals
	listed listedWorks
}

func NewLists(pool *pgxpool.Pool) *Lists {
	return &Lists{pool: pool, q: sqlcgen.New(pool)}
}

const ratingAggJoin = ` LEFT JOIN (SELECT work_id, SUM(overall) AS rsum, COUNT(*) AS rcnt
	FROM galgame_rating GROUP BY work_id) rt ON rt.work_id = g.id`

const viewOneDayExpr = "COALESCE((SELECT SUM(d.count) FROM galgame_view_daily d " +
	"WHERE d.entity_id = g.id AND d.day = CURRENT_DATE), 0)"

func listSortColumn(field string) string {
	switch field {
	case "created":
		return "g.created"
	case "view":
		return "g.view"
	case "view_1d":
		return viewOneDayExpr
	case "view_7d":
		return "g.view_7d"
	case "view_30d":
		return "g.view_30d"
	case "release_date":
		return "g.release_date"
	default:
		return "g.resource_update_time"
	}
}

func (r *Lists) ListIDs(ctx context.Context, f model.GalgameListFilter) (ids []int, total int64, err error) {
	sortCol := listSortColumn(f.SortField)
	ratingSort := f.SortField == "rating"
	ratingFilter := f.MinRatingCount > 0 || f.MinRating > 0

	var bayes, ratings string
	if ratingSort || ratingFilter {
		bayes, ratings = r.bayesianExpr(ctx), ratingAggJoin
	}

	order := sortDirection(f.SortOrder)
	orderClause := sortCol + " " + order
	switch {
	case ratingSort:
		orderClause = "(rt.rcnt IS NULL), " + bayes + " " + order
	case sortCol == "g.release_date":
		orderClause += " NULLS LAST"
	}
	// Ties are the rule here, not the exception: most of the table shares
	// view = 0, a busy release day shares a date, and every unmirrored row
	// shares NULL. An ORDER BY that stops at the tied column leaves the rest to
	// the planner, which is free to answer two pages differently - the same row
	// on both, another on neither.
	orderClause += ", g.id " + order

	w := listWhere(f, bayes)
	from := "FROM galgame g" + ratings + w.SQL()
	if total, err = r.totals.get(f, func() (int64, error) {
		return database.Value[int64](ctx, r.pool, "SELECT COUNT(*) "+from, w.Args()...)
	}); err != nil {
		return nil, 0, err
	}
	page := w.Bind(" ORDER BY "+orderClause+" LIMIT ? OFFSET ?", f.Limit, (f.Page-1)*f.Limit)
	ids, err = database.Column[int](ctx, r.pool, "SELECT g.id "+from+page, w.Args()...)
	return ids, total, err
}

// OrderRestrictIDs ranks one entity's catalog membership by a forum-side column.
// The members are catalog's, so a large share of them have no row in `galgame`
// at all and no value to rank on; those keep the order the walk delivered them
// in and follow everything that could be ranked. `g.id IS NULL` is what carries
// that, not NULLS LAST: view_1d COALESCEs to 0 and the bayesian score falls back
// to the prior mean, so a member the forum has never seen would otherwise tie
// with real rows instead of dropping out of the ranking.
func (r *Lists) OrderRestrictIDs(ctx context.Context, ids []int, f model.GalgameListFilter) []int {
	if len(ids) < 2 {
		return ids
	}
	order := sortDirection(f.SortOrder)
	from := "FROM unnest($1::int[]) WITH ORDINALITY AS m(id, ord) LEFT JOIN galgame g ON g.id = m.id"
	orderClause := listSortColumn(f.SortField) + " " + order + " NULLS LAST"
	if f.SortField == "rating" {
		from += ratingAggJoin
		orderClause = "(rt.rcnt IS NULL), " + r.bayesianExpr(ctx) + " " + order
	}
	out, err := database.Column[int](ctx, r.pool, "SELECT m.id "+from+" ORDER BY (g.id IS NULL), "+orderClause+", m.ord", ids)
	if errors.Is(err, context.Canceled) {
		return ids
	}
	if err != nil || len(out) != len(ids) {
		// Catalog's order is the correct page either way, so the fallback costs
		// the ranking and nothing else - but it is invisible from the page, and
		// a short count would quietly drop members off the end of the list.
		slog.Error("order catalog members: 排序失败, 回退到目录顺序",
			"sort_field", f.SortField, "members", len(ids), "ranked", len(out), "error", err)
		return ids
	}
	return out
}
