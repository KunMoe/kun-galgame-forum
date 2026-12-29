package apiv1

import (
	"strconv"

	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/galgame/client"
	"kun-galgame-api/internal/platform/galgame/workrepr"
	"kun-galgame-api/pkg/problem"
)

// filterTree holds what catalog's GET cannot say: any-of and none-of groups,
// tag descendants, platforms, original languages and playtime. The GET's own
// parameters stay in the query, which catalog ANDs with the tree.
func (in *listLibraryWorksInput) filterTree() (client.WorksFilter, bool) {
	tag := func(id int64) client.WorksFilter {
		s := strconv.FormatInt(id, 10)
		if in.IncludeTagDescendants {
			return client.WorksFilter{TagTree: s}
		}
		return client.WorksFilter{TagID: s}
	}
	var all []client.WorksFilter
	if in.IncludeTagDescendants {
		for _, id := range in.Tags() {
			all = append(all, tag(id))
		}
	}
	if g, ok := anyOf(decimalIDs(in.AnyTagIDs), tag); ok {
		all = append(all, g)
	}
	if g, ok := anyOf(decimalIDs(in.NoneTagIDs), tag); ok {
		all = append(all, client.WorksFilter{Not: &g})
	}
	if g, ok := anyOf(decimalIDs(in.CompanyIDs), func(id int64) client.WorksFilter {
		return client.WorksFilter{CompanyID: strconv.FormatInt(id, 10)}
	}); ok {
		all = append(all, g)
	}
	if g, ok := anyOf(in.Platforms, func(p workrepr.ResourcePlatform) client.WorksFilter {
		return client.WorksFilter{Platform: string(p)}
	}); ok {
		all = append(all, g)
	}
	if g, ok := anyOf(in.OriginalLanguages, func(l OriginalLanguage) client.WorksFilter {
		return client.WorksFilter{OLang: catalogOriginalLanguages[l]}
	}); ok {
		all = append(all, g)
	}
	if n := in.MinPlaytimeMinutes; n > 0 {
		all = append(all, client.WorksFilter{PlaytimeMin: &n})
	}
	if n := in.MaxPlaytimeMinutes; n > 0 {
		all = append(all, client.WorksFilter{PlaytimeMax: &n})
	}
	if len(all) == 0 {
		return client.WorksFilter{}, false
	}
	return client.WorksFilter{And: all}, true
}

func (in *listLibraryWorksInput) checkPlaytime() *problem.Problem {
	if in.MinPlaytimeMinutes > 0 && in.MaxPlaytimeMinutes > 0 && in.MinPlaytimeMinutes > in.MaxPlaytimeMinutes {
		return problem.New(problem.CodeInvalidParameter, "min_playtime_minutes is above max_playtime_minutes.",
			problem.AtParameter("min_playtime_minutes", problem.ReasonInconsistentWith, "max_playtime_minutes", nil))
	}
	return nil
}

func anyOf[T any](values []T, leaf func(T) client.WorksFilter) (client.WorksFilter, bool) {
	switch len(values) {
	case 0:
		return client.WorksFilter{}, false
	case 1:
		return leaf(values[0]), true
	}
	or := make([]client.WorksFilter, len(values))
	for i, v := range values {
		or[i] = leaf(v)
	}
	return client.WorksFilter{Or: or}, true
}

func decimalIDs(raw []repr.DecimalID) []int64 {
	out := make([]int64, 0, len(raw))
	for _, s := range raw {
		if id, ok := repr.ParseID(s); ok {
			out = append(out, int64(id))
		}
	}
	return out
}
