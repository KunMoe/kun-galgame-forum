package entityapiv1

import (
	"net/http"

	"kun-galgame-api/internal/infrastructure/httpapi"

	"github.com/danielgtaylor/huma/v2"
)

const (
	notFoundDesc   = "NOT_FOUND when no such entity is visible."
	mergedDesc     = "ENTITY_MERGED when the entity was merged into another; current_id names it."
	unavailableMsg = "SERVICE_UNAVAILABLE when catalog cannot be reached."
)

func op(id, path, summary, desc string, tags []string, errs map[int]string) huma.Operation {
	return httpapi.Public(huma.Operation{
		OperationID: id,
		Method:      http.MethodGet,
		Path:        path,
		Summary:     summary,
		Description: desc,
		Tags:        tags,
		Responses:   problemResponses(errs),
	})
}

func Register(s *Service) func(huma.API) {
	return func(api huma.API) {
		tags := []string{"galgame-tags"}
		huma.Register(api, op("listTags", "/tags", "List galgame tags",
			"Without q or ids: every visible tag catalog files works under, most works first, ties broken by ascending id. "+
				"ids resolves the named tags in request order; absent or invisible ids are omitted. "+
				"q and ids cannot both be set. Hidden tags never appear; adult tags only with include_nsfw=true. A page-number collection.",
			tags, map[int]string{400: "INVALID_PARAMETER when page × limit is too deep, q and ids are both set, or ids is malformed or longer than 100.", 503: unavailableMsg}), s.listTags)
		huma.Register(api, op("getTag", "/tags/{tag_id}", "Get a galgame tag",
			"An adult tag is NOT_FOUND unless include_nsfw=true, the same answer as a tag that does not exist.",
			tags, map[int]string{404: notFoundDesc, 503: unavailableMsg}), s.getTag)
		huma.Register(api, op("listTagDescendants", "/tags/{tag_id}/descendants", "List the tags below a tag",
			"Every tag below the tag at any depth, nearest first (shortest path, then id): what blocking it with its subtags (exclude_tag_trees) blocks. "+
				"Each item's parent_ids name its parents among the items and the tag itself, so the subtree can be drawn; a tag with several parents is drawn under each. "+
				"Adult tags, and tags reached only through them, are left out unless include_nsfw=true. Not paginated: the largest subtree is about 600 tags.",
			tags, map[int]string{404: notFoundDesc, 503: unavailableMsg}), s.listTagDescendants)
		huma.Register(api, op("listTagWorks", "/tags/{tag_id}/works", "List a tag's works", worksDescription,
			tags, map[int]string{400: "INVALID_PARAMETER when page × limit is too deep.", 404: notFoundDesc, 503: unavailableMsg}), s.listTagWorks)
		huma.Register(api, op("listTaggedWorks", "/tagged-works", "List works carrying every given tag",
			"Catalog's own search population, newest release first; unlike a tag's works collection it takes no forum filter or sort. "+
				"Works whose original language is neither Japanese nor Chinese are left out unless include_all_original_languages=true. "+
				"A page-number collection.",
			tags, map[int]string{400: "INVALID_PARAMETER when tag_ids is empty, longer than 10, or not ids, or page × limit is too deep.", 503: unavailableMsg}), s.listTaggedWorks)

		companies := []string{"galgame-companies"}
		huma.Register(api, op("listCompanies", "/companies", "List galgame companies",
			"Without q or ids: every company catalog files works under, most works first, ties broken by ascending id. "+
				"ids resolves the named companies in request order; absent ids are omitted. q and ids cannot both be set. A page-number collection.",
			companies, map[int]string{400: "INVALID_PARAMETER when page × limit is too deep, q and ids are both set, or ids is malformed or longer than 100.", 503: unavailableMsg}), s.listCompanies)
		huma.Register(api, op("getCompany", "/companies/{company_id}", "Get a galgame company", "",
			companies, map[int]string{404: notFoundDesc + " " + mergedDesc, 503: unavailableMsg}), s.getCompany)
		huma.Register(api, op("listCompanyWorks", "/companies/{company_id}/works", "List a company's works",
			worksDescription+" A company's works include its imprints' works; via narrows to one or the other.",
			companies, map[int]string{400: "INVALID_PARAMETER when page × limit is too deep.", 404: notFoundDesc + " " + mergedDesc, 503: unavailableMsg}), s.listCompanyWorks)
		huma.Register(api, op("getCompanyGraph", "/companies/{company_id}/graph", "Get a company's family graph",
			"Parent companies, subsidiaries, imprints, renames and spin-offs around the company.",
			companies, map[int]string{404: notFoundDesc, 503: unavailableMsg}), s.getCompanyGraph)
		huma.Register(api, op("getWikiCompanyRedirect", "/wiki-company-redirects/{wiki_company_id}", "Resolve a retired wiki company id",
			"The retired galgame wiki numbered companies on its own; old links carry those numbers.",
			companies, map[int]string{404: "NOT_FOUND when the number maps to no company.", 503: unavailableMsg}), s.getWikiCompanyRedirect)

		engines := []string{"galgame-engines"}
		huma.Register(api, op("listEngines", "/engines", "List galgame engines",
			"Every engine catalog records, most works first, ties broken by ascending id. A page-number collection.",
			engines, map[int]string{400: "INVALID_PARAMETER when page × limit is too deep.", 503: unavailableMsg}), s.listEngines)
		huma.Register(api, op("getEngine", "/engines/{engine_id}", "Get a galgame engine", "",
			engines, map[int]string{404: notFoundDesc, 503: unavailableMsg}), s.getEngine)
		huma.Register(api, op("listEngineWorks", "/engines/{engine_id}/works", "List an engine's works", worksDescription,
			engines, map[int]string{400: "INVALID_PARAMETER when page × limit is too deep.", 404: notFoundDesc, 503: unavailableMsg}), s.listEngineWorks)

		series := []string{"galgame-series"}
		huma.Register(api, op("listSeries", "/series", "List galgame series",
			"Without q: series with at least one work the forum lists, most listed works first, ties broken by ascending id. A page-number collection.",
			series, map[int]string{400: "INVALID_PARAMETER when page × limit is too deep.", 503: unavailableMsg}), s.listSeries)
		huma.Register(api, op("getSeries", "/series/{series_id}", "Get a galgame series", "",
			series, map[int]string{404: notFoundDesc, 503: unavailableMsg}), s.getSeries)
		huma.Register(api, op("listSeriesWorks", "/series/{series_id}/works", "List a series' works", worksDescription,
			series, map[int]string{400: "INVALID_PARAMETER when page × limit is too deep.", 404: notFoundDesc, 503: unavailableMsg}), s.listSeriesWorks)

		credits := []string{"galgame-credit-names"}
		huma.Register(api, op("listCreditNames", "/credit-names", "Search credit names",
			"The names staff and voice actors are credited under. A page-number collection.",
			credits, map[int]string{400: "INVALID_PARAMETER when q is only whitespace or page × limit exceeds 100.", 503: unavailableMsg}), s.listCreditNames)
		huma.Register(api, op("getCreditName", "/credit-names/{credit_name_id}", "Get a credit name", "",
			credits, map[int]string{404: notFoundDesc + " " + mergedDesc, 503: unavailableMsg}), s.getCreditName)
		huma.Register(api, op("listCreditNameCredits", "/credit-names/{credit_name_id}/credits", "List a credit name's credits",
			"Works credited to the name, in catalog's order. A cursor collection.",
			credits, map[int]string{400: "INVALID_CURSOR when the cursor is broken or was made with another include_nsfw.", 404: notFoundDesc + " " + mergedDesc, 503: unavailableMsg}), s.listCreditNameCredits)

		characters := []string{"galgame-characters"}
		huma.Register(api, op("listCharacters", "/characters", "Search characters", "A page-number collection.",
			characters, map[int]string{400: "INVALID_PARAMETER when q is only whitespace or page × limit exceeds 100.", 503: unavailableMsg}), s.listCharacters)
		huma.Register(api, op("getCharacter", "/characters/{character_id}", "Get a character", "",
			characters, map[int]string{404: notFoundDesc + " " + mergedDesc, 503: unavailableMsg}), s.getCharacter)
		huma.Register(api, op("listCharacterAppearances", "/characters/{character_id}/appearances", "List a character's appearances",
			"Works the character appears in, with who voices it there, in catalog's order. A cursor collection.",
			characters, map[int]string{400: "INVALID_CURSOR when the cursor is broken or was made with another include_nsfw.", 404: notFoundDesc + " " + mergedDesc, 503: unavailableMsg}), s.listCharacterAppearances)

		traits := []string{"galgame-traits"}
		huma.Register(api, op("listTraits", "/traits", "List character traits",
			"Without q, ids or parent_id: the root groups (hair, eyes, personality, …) in catalog's order. "+
				"parent_id lists the traits directly below one, ids resolves the named traits in request order, q searches every name. "+
				"Adult traits only with include_nsfw=true. A page-number collection.",
			traits, map[int]string{400: "INVALID_PARAMETER when page × limit is too deep, more than one of q, ids and parent_id is set, or ids is malformed or longer than 100.", 503: unavailableMsg}), s.listTraits)
		huma.Register(api, op("getTrait", "/traits/{trait_id}", "Get a character trait",
			"An adult trait is NOT_FOUND unless include_nsfw=true, the same answer as a trait that does not exist.",
			traits, map[int]string{404: notFoundDesc, 503: unavailableMsg}), s.getTrait)
	}
}
