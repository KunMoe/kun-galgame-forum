package repository

import (
	"context"
	"encoding/json"
	"log/slog"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/galgame/model"
	"kun-galgame-api/internal/platform/galgame/resourcevocab"

	"gorm.io/gorm"
)

const bayesianPriorC = 10.0

const ratingAggJoin = "LEFT JOIN (SELECT work_id, SUM(overall) AS rsum, " +
	"COUNT(*) AS rcnt FROM galgame_rating GROUP BY work_id) rt " +
	"ON rt.work_id = g.id"

type GalgameListRepository struct {
	totals listTotals
	db     *gorm.DB
	listed listedWorks
}

func NewGalgameListRepository(db *gorm.DB) *GalgameListRepository {
	return &GalgameListRepository{db: db}
}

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

func (r *GalgameListRepository) ListIDs(ctx context.Context, f model.GalgameListFilter) (ids []int, total int64, err error) {
	sortCol := listSortColumn(f.SortField)
	isSubquerySort := f.SortField == "view_1d"

	ratingSort := f.SortField == "rating"
	ratingFilter := f.MinRatingCount > 0 || f.MinRating > 0

	var bayes string
	if ratingSort || ratingFilter {
		bayes = r.bayesianExpr(ctx)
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
	// the planner, which is free to answer two pages differently — the same row
	// on both, another on neither.
	orderClause += ", g.id " + order

	type idRow struct {
		ID int `gorm:"column:id"`
	}

	if !f.HasResourcePredicate() {
		build := func() *gorm.DB {
			q := applyCatalogGates(applyPublished(r.db.Table("galgame g"), f), f)
			if f.RestrictIDs != nil {
				q = q.Where("g.id = ANY(?::int[])", intArrayLit(f.RestrictIDs))
			}
			// Not NOT (g.id = ANY(?)): once pgx's cached statement runs on a generic
			// plan, that compares every row against the whole array — 100k rows
			// against 49k ids took 5.9 s; this form hashes them in 12 ms.
			if len(f.ExcludeIDs) > 0 {
				q = q.Where("g.id NOT IN (SELECT unnest(?::int[]))", intArrayLit(f.ExcludeIDs))
			}
			if ratingSort || ratingFilter {
				q = q.Joins(ratingAggJoin)
			}
			q = applyReleaseFilter(q, f)
			q = applyCollectedFilter(q, f)
			q = applyGameTypeFilter(q, f)
			if ratingFilter {
				q = applyRatingFilter(q, f, bayes)
			}
			if !f.Indexed && !f.ShowNoResource {
				q = q.Where("EXISTS (SELECT 1 FROM galgame_resource gr WHERE gr.work_id = g.id)")
			}
			return q
		}
		if total, err = r.totals.get(f, func() (n int64, err error) {
			err = build().Select("COUNT(*)").Scan(&n).Error
			return n, err
		}); err != nil {
			return nil, 0, err
		}
		var rows []idRow
		if err = build().
			Select("g.id").
			Order(orderClause).
			Offset((f.Page - 1) * f.Limit).Limit(f.Limit).
			Scan(&rows).Error; err != nil {
			return nil, 0, err
		}
		ids = make([]int, len(rows))
		for i, row := range rows {
			ids[i] = row.ID
		}
		return
	}

	inner := applyCatalogGates(applyPublished(r.db.Table("galgame g").
		Select("DISTINCT g.id").
		Joins("JOIN galgame_resource gr ON gr.work_id = g.id"), f), f)
	if f.RestrictIDs != nil {
		inner = inner.Where("g.id = ANY(?::int[])", intArrayLit(f.RestrictIDs))
	}
	if len(f.ExcludeIDs) > 0 {
		inner = inner.Where("g.id NOT IN (SELECT unnest(?::int[]))", intArrayLit(f.ExcludeIDs))
	}
	if ratingFilter {
		inner = inner.Joins(ratingAggJoin)
	}

	inner = applyReleaseFilter(inner, f)
	inner = applyCollectedFilter(inner, f)
	inner = applyGameTypeFilter(inner, f)
	if f.Type != "" && f.Type != "all" {
		inner = inner.Where("gr.type = ?", f.Type)
	}
	// Platform and runtime both answer "where does it run", so picking 安卓 and
	// 模拟器 means either. ANDed on one resource row, that pair kept only the 844
	// works whose emulator pack was also filed under Android, out of ~2,900.
	inner = applyJSONOverlap(inner,
		jsonAxis{"gr.platforms", axisKeys(f.PlatformAxis, f.PlatformAxes)},
		jsonAxis{"gr.runtimes", axisKeys("", resourcevocab.RuntimeFilter(f.RuntimeAxes))})
	inner = applyJSONOverlap(inner, jsonAxis{"gr.languages", axisKeys(f.LanguageAxis, f.LanguageAxes)})
	if len(f.IncludeProviders) > 0 {
		inner = inner.Where("gr.provider && ?", providerArrayLit(f.IncludeProviders))
	}
	if len(f.ExcludeOnlyProviders) > 0 {
		allowed := providersExcluding(f.ExcludeOnlyProviders)
		if len(allowed) == 0 {
			inner = inner.Where("1 = 0")
		} else {
			inner = inner.Where("gr.provider && ?", providerArrayLit(allowed))
		}
	}
	if ratingFilter {
		inner = applyRatingFilter(inner, f, bayes)
	}

	if total, err = r.totals.get(f, func() (n int64, err error) {
		err = r.db.Table("(?) AS sub", inner).Select("COUNT(*)").Scan(&n).Error
		return n, err
	}); err != nil {
		return nil, 0, err
	}

	main := applyPublished(r.db.Table("galgame g").
		Select("g.id").
		Joins("JOIN galgame_resource gr ON gr.work_id = g.id"), f)
	groupBy := "g.id, " + sortCol
	if isSubquerySort {
		groupBy = "g.id"
	}
	if ratingSort {
		main = main.Joins(ratingAggJoin)
		groupBy = "g.id, rt.rsum, rt.rcnt"
	}

	var rows []idRow
	if err = main.
		Where("gr.work_id IN (?)", inner).
		Group(groupBy).
		Order(orderClause).
		Offset((f.Page - 1) * f.Limit).Limit(f.Limit).
		Scan(&rows).Error; err != nil {
		return nil, 0, err
	}

	ids = make([]int, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	return
}

// OrderRestrictIDs ranks one entity's catalog membership by a forum-side column.
// The members are catalog's, so a large share of them have no row in `galgame`
// at all and no value to rank on; those keep the order the walk delivered them
// in and follow everything that could be ranked. `g.id IS NULL` is what carries
// that, not NULLS LAST: view_1d COALESCEs to 0 and the bayesian score falls back
// to the prior mean, so a member the forum has never seen would otherwise tie
// with real rows instead of dropping out of the ranking.
func (r *GalgameListRepository) OrderRestrictIDs(ctx context.Context, ids []int, f model.GalgameListFilter) []int {
	if len(ids) < 2 {
		return ids
	}
	order := sortDirection(f.SortOrder)

	q := r.db.Table("unnest(?::int[]) WITH ORDINALITY AS m(id, ord)", intArrayLit(ids)).
		Joins("LEFT JOIN galgame g ON g.id = m.id")

	orderClause := listSortColumn(f.SortField) + " " + order + " NULLS LAST"
	if f.SortField == "rating" {
		q = q.Joins(ratingAggJoin)
		orderClause = "(rt.rcnt IS NULL), " + r.bayesianExpr(ctx) + " " + order
	}

	type idRow struct {
		ID int `gorm:"column:id"`
	}
	var rows []idRow
	err := q.Select("m.id").
		Order("(g.id IS NULL), " + orderClause + ", m.ord").
		Scan(&rows).Error
	if err != nil || len(rows) != len(ids) {
		// Catalog's order is the correct page either way, so the fallback costs
		// the ranking and nothing else — but it is invisible from the page, and
		// a short count would quietly drop members off the end of the list.
		slog.Error("order catalog members: 排序失败, 回退到目录顺序",
			"sort_field", f.SortField, "members", len(ids), "ranked", len(rows), "error", err)
		return ids
	}
	out := make([]int, len(rows))
	for i, row := range rows {
		out[i] = row.ID
	}
	return out
}

// RatingPriorMean is the Bayesian prior: the mean of the ratings on works
// catalog still shows, so a deleted work's ratings stop moving every score.
func RatingPriorMean(ctx context.Context, db database.Conn) (float64, error) {
	return database.Value[float64](ctx, db, `SELECT COALESCE(AVG(r.overall), 0)::float8 FROM galgame_rating r
		LEFT JOIN galgame g ON g.id = r.work_id WHERE COALESCE(g.catalog_rendered, true)`)
}

// The prior is an AVG over every rating, and the card scores, rating-sorted
// lists and the rating ranking ran it on each request: ~7M calls by
// 2026-10-31, the top forum query by DB time. Every caller must use this.
const ratingPriorTTL = 5 * time.Minute

var ratingPrior struct {
	sync.Mutex
	mean float64
	at   time.Time
}

func CachedRatingPriorMean(ctx context.Context, db database.Conn) float64 {
	ratingPrior.Lock()
	defer ratingPrior.Unlock()
	if time.Since(ratingPrior.at) < ratingPriorTTL {
		return ratingPrior.mean
	}
	if m, err := RatingPriorMean(ctx, db); err == nil {
		ratingPrior.mean, ratingPrior.at = m, time.Now()
	}
	return ratingPrior.mean
}

func (r *GalgameListRepository) bayesianExpr(ctx context.Context) string {
	m := CachedRatingPriorMean(ctx, database.PoolOf(r.db))
	c := strconv.FormatFloat(bayesianPriorC, 'f', -1, 64)
	ms := strconv.FormatFloat(m, 'f', 6, 64)
	return "(" + c + " * " + ms + " + COALESCE(rt.rsum, 0)) / (" +
		c + " + COALESCE(rt.rcnt, 0))"
}

type RatingInfo struct {
	Score float64
	Count int
}

// CollectedMonth is one (year, month) pair that actually has collected rows in
// the same population the /galgame list serves — published, carrying a resource,
// and past the reader's own SFW gate.
type CollectedMonth struct {
	Year  int `gorm:"column:year" json:"year"`
	Month int `gorm:"column:month" json:"month"`
}

func (r *GalgameListRepository) ListCollectedCalendar(isSFW bool) ([]CollectedMonth, error) {
	var rows []CollectedMonth
	q := r.db.Table("galgame g").
		Select("EXTRACT(YEAR FROM g.created)::int AS year, EXTRACT(MONTH FROM g.created)::int AS month").
		Where("g.published").
		Where("EXISTS (SELECT 1 FROM galgame_resource gr WHERE gr.work_id = g.id)")
	err := applyCatalogGates(q, model.GalgameListFilter{SFWOnly: isSFW}).
		Group("EXTRACT(YEAR FROM g.created)::int, EXTRACT(MONTH FROM g.created)::int").
		Order("EXTRACT(YEAR FROM g.created)::int DESC, EXTRACT(MONTH FROM g.created)::int ASC").
		Scan(&rows).Error
	if rows == nil {
		rows = []CollectedMonth{}
	}
	return rows, err
}

func (r *GalgameListRepository) BayesianRatings(ctx context.Context, ids []int) map[int]RatingInfo {
	out := make(map[int]RatingInfo, len(ids))
	if len(ids) == 0 {
		return out
	}
	m := CachedRatingPriorMean(ctx, database.PoolOf(r.db))

	type aggRow struct {
		WorkID int     `gorm:"column:work_id"`
		Rsum   float64 `gorm:"column:rsum"`
		Rcnt   int     `gorm:"column:rcnt"`
	}
	var rows []aggRow
	r.db.Table("galgame_rating").
		Select("work_id, SUM(overall) AS rsum, COUNT(*) AS rcnt").
		Where("work_id IN ?", ids).
		Group("work_id").
		Scan(&rows)

	for _, row := range rows {
		if row.Rcnt == 0 {
			continue
		}
		score := (bayesianPriorC*m + row.Rsum) / (bayesianPriorC + float64(row.Rcnt))
		out[row.WorkID] = RatingInfo{
			Score: math.Round(score*10) / 10,
			Count: row.Rcnt,
		}
	}
	return out
}

func applyRatingFilter(q *gorm.DB, f model.GalgameListFilter, bayes string) *gorm.DB {
	if f.MinRatingCount > 0 {
		q = q.Where("COALESCE(rt.rcnt, 0) >= ?", f.MinRatingCount)
	}
	if f.MinRating > 0 {
		q = q.Where(bayes+" >= ?", f.MinRating)
	}
	return q
}

func applyReleaseFilter(q *gorm.DB, f model.GalgameListFilter) *gorm.DB {
	if f.ReleasedFrom != "" {
		q = q.Where("g.release_date >= ?", f.ReleasedFrom)
	}
	if f.ReleasedTo != "" {
		q = q.Where("g.release_date <= ?", f.ReleasedTo)
	}
	if len(f.ReleasedMonths) > 0 {
		q = q.Where("EXTRACT(MONTH FROM g.release_date)::int IN ?", f.ReleasedMonths)
	}
	return q
}

// CollectedAt filters on the forum-local row creation time (g.created), the
// moment the entry first went live here. The upper bound is exclusive day-after
// so a timestamp on the chosen day is included.
func applyCollectedFilter(q *gorm.DB, f model.GalgameListFilter) *gorm.DB {
	if f.CollectedFrom != "" {
		q = q.Where("g.created >= ?::date", f.CollectedFrom)
	}
	if f.CollectedTo != "" {
		q = q.Where("g.created < ?::date + interval '1 day'", f.CollectedTo)
	}
	if len(f.CollectedMonths) > 0 {
		q = q.Where("EXTRACT(MONTH FROM g.created)::int IN ?", f.CollectedMonths)
	}
	return q
}

func applyGameTypeFilter(q *gorm.DB, f model.GalgameListFilter) *gorm.DB {
	switch f.GameType {
	case "", "all":
		return q
	case "uncategorized":
		return q.Where("NOT EXISTS (SELECT 1 FROM galgame_rating grt WHERE grt.work_id = g.id AND grt.galgame_type <> '[]'::jsonb)")
	default:
		return q.Where(
			"EXISTS (SELECT 1 FROM galgame_rating grt WHERE grt.work_id = g.id AND grt.galgame_type @> ?)",
			"[\""+f.GameType+"\"]",
		)
	}
}

// `published` is sticky since 078, so on a list that already requires a resource
// it filters exactly one thing: the rows a hide/ban unpublished. Dropping it put
// banned Galgame back on /galgame — since 070 a ban stops deleting resources.
func applyPublished(q *gorm.DB, f model.GalgameListFilter) *gorm.DB {
	if f.ShowNoResource && !f.Indexed {
		return q
	}
	return q.Where("g.published")
}

// The gates that actually hide a work are catalog's, applied when the page is
// hydrated — these only decide which ids get that far, so a page is not cut
// short by rows catalog then drops. NULL is "the sync has not seen this row
// yet". It passed until 2026-09-24, so a fresh column would not empty every
// list; it fails closed now that the column is full, and the verify lane asks
// never-checked rows first, so a new row waits one tick.
func applyCatalogGates(q *gorm.DB, f model.GalgameListFilter) *gorm.DB {
	q = q.Where("g.catalog_rendered")
	if f.JaZhOriginalOnly {
		q = q.Where(model.JaZhOriginalSQL)
	}
	if !f.SFWOnly {
		return q
	}
	return q.Where("g.content_limit = 'sfw'")
}

func providerArrayLit(providers []string) string {
	return "{" + strings.Join(providers, ",") + "}"
}

// The entity pages build their filter straight from the raw query string, so
// this is the only thing standing between ?sortOrder= and the ORDER BY.
func sortDirection(order string) string {
	if strings.EqualFold(order, "asc") {
		return "ASC"
	}
	return "DESC"
}

func jsonKeyArray(key string) string {
	raw, _ := json.Marshal([]string{key})
	return string(raw)
}

func intArrayLit(ids []int) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.Itoa(id)
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func axisKeys(single string, many []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(many)+1)
	add := func(k string) {
		if k == "" || seen[k] {
			return
		}
		seen[k] = true
		out = append(out, k)
	}
	add(single)
	for _, k := range many {
		add(k)
	}
	return out
}

type jsonAxis struct {
	column string
	keys   []string
}

func applyJSONOverlap(q *gorm.DB, axes ...jsonAxis) *gorm.DB {
	var conds []string
	var args []any
	for _, axis := range axes {
		for _, k := range axis.keys {
			conds = append(conds, axis.column+" @> ?::jsonb")
			args = append(args, jsonKeyArray(k))
		}
	}
	if len(conds) == 0 {
		return q
	}
	return q.Where("("+strings.Join(conds, " OR ")+")", args...)
}

func providersExcluding(excluded []string) []string {
	exSet := map[string]bool{}
	for _, e := range excluded {
		exSet[e] = true
	}
	out := make([]string, 0, len(resourcevocab.ProviderKeys))
	for _, p := range resourcevocab.ProviderKeys {
		if !exSet[p] {
			out = append(out, p)
		}
	}
	return out
}
