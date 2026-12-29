package repository

import (
	"encoding/json"
	"strings"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/galgame/model"
	"kun-galgame-api/internal/platform/galgame/resourcevocab"
)

func listWhere(f model.GalgameListFilter, bayes string) *database.Where {
	w := &database.Where{}
	byResource := f.HasResourcePredicate()

	// `published` is sticky since 078, so on a list that already requires a
	// resource it filters exactly one thing: the rows a hide/ban unpublished.
	// Dropping it put banned Galgame back on /galgame - since 070 a ban stops
	// deleting resources.
	if f.Indexed || !f.ShowNoResource {
		w.And("g.published")
	}
	catalogGates(w, f)
	if f.RestrictIDs != nil {
		w.And("g.id = ANY(?::int[])", f.RestrictIDs)
	}
	// Not NOT (g.id = ANY(?)): once pgx's cached statement runs on a generic
	// plan, that compares every row against the whole array - 100k rows
	// against 49k ids took 5.9 s; this form hashes them in 12 ms.
	if len(f.ExcludeIDs) > 0 {
		w.And("g.id NOT IN (SELECT unnest(?::int[]))", f.ExcludeIDs)
	}
	releasedIn(w, f)
	collectedIn(w, f)
	gameType(w, f.GameType)
	if f.MinRatingCount > 0 {
		w.And("COALESCE(rt.rcnt, 0) >= ?", f.MinRatingCount)
	}
	if f.MinRating > 0 {
		w.And(bayes+" >= ?::float8", f.MinRating)
	}
	switch {
	case byResource:
		offering(w, f)
	case !f.Indexed && !f.ShowNoResource:
		w.And("EXISTS (SELECT 1 FROM galgame_resource gr WHERE gr.work_id = g.id)")
	}
	return w
}

// The gates that actually hide a work are catalog's, applied when the page is
// hydrated - these only decide which ids get that far, so a page is not cut
// short by rows catalog then drops. NULL is "the sync has not seen this row
// yet". It passed until 2026-09-24, so a fresh column would not empty every
// list; it fails closed now that the column is full, and the verify lane asks
// never-checked rows first, so a new row waits one tick.
func catalogGates(w *database.Where, f model.GalgameListFilter) {
	w.And("g.catalog_rendered")
	if f.JaZhOriginalOnly {
		w.And(model.JaZhOriginalSQL)
	}
	if f.SFWOnly {
		w.And("g.content_limit = 'sfw'")
	}
}

func releasedIn(w *database.Where, f model.GalgameListFilter) {
	if f.ReleasedFrom != "" {
		w.And("g.release_date >= ?::date", f.ReleasedFrom)
	}
	if f.ReleasedTo != "" {
		w.And("g.release_date <= ?::date", f.ReleasedTo)
	}
	if len(f.ReleasedMonths) > 0 {
		w.And("EXTRACT(MONTH FROM g.release_date)::int = ANY(?::int[])", f.ReleasedMonths)
	}
}

// The collected dates filter on the forum-local row creation time (g.created),
// the moment the entry first went live here. The upper bound is exclusive
// day-after so a timestamp on the chosen day is included.
func collectedIn(w *database.Where, f model.GalgameListFilter) {
	if f.CollectedFrom != "" {
		w.And("g.created >= ?::date", f.CollectedFrom)
	}
	if f.CollectedTo != "" {
		w.And("g.created < ?::date + interval '1 day'", f.CollectedTo)
	}
	if len(f.CollectedMonths) > 0 {
		w.And("EXTRACT(MONTH FROM g.created)::int = ANY(?::int[])", f.CollectedMonths)
	}
}

func gameType(w *database.Where, name string) {
	switch name {
	case "", "all":
	case "uncategorized":
		w.And("NOT EXISTS (SELECT 1 FROM galgame_rating grt WHERE grt.work_id = g.id AND grt.galgame_type <> '[]'::jsonb)")
	default:
		w.And("EXISTS (SELECT 1 FROM galgame_rating grt WHERE grt.work_id = g.id AND grt.galgame_type @> ?::jsonb)", jsonKeyArray(name))
	}
}

// offering keeps the works with one resource that matches every axis.
func offering(w *database.Where, f model.GalgameListFilter) {
	conds := []string{"gr.work_id = g.id"}
	var args []any
	and := func(cond string, values []any) {
		conds, args = append(conds, cond), append(args, values...)
	}
	if f.Type != "" && f.Type != "all" {
		and("gr.type = ?", []any{f.Type})
	}
	// Platform and runtime both answer "where does it run", so picking 安卓 and
	// 模拟器 means either. ANDed on one resource row, that pair kept only the 844
	// works whose emulator pack was also filed under Android, out of ~2,900.
	and(holdsAny(jsonAxis{"gr.platforms", axisKeys(f.PlatformAxis, f.PlatformAxes)},
		jsonAxis{"gr.runtimes", axisKeys("", resourcevocab.RuntimeFilter(f.RuntimeAxes))}))
	and(holdsAny(jsonAxis{"gr.languages", axisKeys(f.LanguageAxis, f.LanguageAxes)}))
	if len(f.IncludeProviders) > 0 {
		and("gr.provider && ?::text[]", []any{f.IncludeProviders})
	}
	if len(f.ExcludeOnlyProviders) > 0 {
		and("gr.provider && ?::text[]", []any{providersExcluding(f.ExcludeOnlyProviders)})
	}
	w.And("EXISTS (SELECT 1 FROM galgame_resource gr WHERE "+strings.Join(conds, " AND ")+")", args...)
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

type jsonAxis struct {
	column string
	keys   []string
}

// holdsAny matches a resource holding any key of any axis, and every resource
// when no key was asked for.
func holdsAny(axes ...jsonAxis) (string, []any) {
	var conds []string
	var args []any
	for _, axis := range axes {
		for _, k := range axis.keys {
			conds = append(conds, axis.column+" @> ?::jsonb")
			args = append(args, jsonKeyArray(k))
		}
	}
	if len(conds) == 0 {
		return "true", nil
	}
	return "(" + strings.Join(conds, " OR ") + ")", args
}

func axisKeys(single string, many []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(many)+1)
	for _, k := range append([]string{single}, many...) {
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, k)
	}
	return out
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
