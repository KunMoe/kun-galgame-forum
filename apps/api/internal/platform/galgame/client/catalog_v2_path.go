package client

import (
	"encoding/base64"
	"net/url"
	"strconv"
	"strings"
)

// v2CatalogDetailInclude is the full include vocabulary of each detail face.
// v1 returned every block by default; v2 returns nothing that was not asked for,
// so a face reached with no include= answers a bare id+name row and the page
// renders empty without erroring. The tokens are the faces' own enums — an
// unknown one is a 400, so this list has to track catalog's collect specs.
var v2CatalogDetailInclude = map[string]string{
	"works":        "titles,refs,relations,credits,releases,popularity,ratings,tags,playtimes,series,platforms,intros,covers,screenshots,characters,companies,engines,links",
	"characters":   "gender,birthday,height_cm,weight_kg,measurements,blood_type,instance_of_id,image,figure,traits,aliases,intros,links",
	"companies":    "aliases,logo,intros,links",
	"credit-names": "aliases,photo,siblings,intros,links",
	"tags":         "intros,children,ancestors",
	"series":       "intros,refs",
}

func v2CatalogPath(path string) string {
	switch {
	case path == "/catalog/works/search":
		return "/v2/catalog/works"
	case strings.HasPrefix(path, "/catalog/labels/") && strings.HasSuffix(path, "/relation-graph"):
		id := strings.TrimSuffix(strings.TrimPrefix(path, "/catalog/labels/"), "/relation-graph")
		return "/v2/catalog/companies/" + id + "/graph"
	case strings.HasPrefix(path, "/catalog/labels"):
		return "/v2/catalog/companies" + strings.TrimPrefix(path, "/catalog/labels")
	case strings.HasPrefix(path, "/catalog/names"):
		return "/v2/catalog/credit-names" + strings.TrimPrefix(path, "/catalog/names")
	case path == "/catalog/calendar/pending", path == "/catalog/calendar/tba":
		return "/v2/catalog/calendar"
	case strings.HasPrefix(path, "/catalog/"):
		return "/v2" + path
	default:
		return "/v2/catalog" + path
	}
}

func v2CatalogQuery(path string, query url.Values) url.Values {
	out := url.Values{}
	for k, vs := range query {
		out[k] = append([]string(nil), vs...)
	}
	for _, flag := range []string{"nsfw", "has_works"} {
		switch out.Get(flag) {
		case "1", "on", "yes":
			out.Set(flag, "true")
		case "0", "off", "no":
			out.Del(flag)
		}
	}
	if entity, ok := v2DetailEntity(v2CatalogPath(path)); ok {
		out.Set("include", v2CatalogDetailInclude[entity])
	} else if inc, ok := v2CatalogListInclude[v2ListEntity(v2CatalogPath(path))]; ok {
		out.Set("include", inc)
	} else if inc := out.Get("include"); inc != "" {
		inc = strings.ReplaceAll(inc, "names", "titles")
		inc = strings.ReplaceAll(inc, "labels", "companies")
		out.Set("include", inc)
	}
	// v1 took a numeric ceiling named `spoilers`; v2 takes a closed enum named
	// `spoiler`, and only on the three faces that have a spoiler axis. Leaving
	// the v1 name behind would not fail — huma drops unknown query parameters
	// silently — it would just answer the default `none` and hide every
	// spoilered tag and trait, which is the bug the ceiling exists to avoid.
	if ceiling := out.Get("spoilers"); ceiling != "" {
		out.Del("spoilers")
		if v2HasSpoilerAxis(v2CatalogPath(path)) {
			n, _ := strconv.Atoi(ceiling)
			out.Set("spoiler", v2SpoilerCeiling(n))
		}
	}
	if lid := out.Get("label_id"); lid != "" {
		out.Del("label_id")
		out.Set("company_id", lid)
	}
	if out.Get("label_rollup") == "1" || out.Get("label_rollup") == "true" {
		out.Del("label_rollup")
		out.Set("company_rollup", "true")
	}
	if t := out.Get("type"); t != "" && (path == "/catalog/search" || strings.HasSuffix(v2CatalogPath(path), "/search")) {
		out.Del("type")
		out.Set("object", v2SearchObject(t))
	}
	if path == "/catalog/search" {
		if page := out.Get("page"); page != "" {
			out.Del("page")
			if n, err := strconv.Atoi(page); err == nil && n > 1 {
				out.Set("cursor", encodePageCursor(n))
			}
		}
	}
	if path == "/catalog/works/search" || path == "/catalog/works" {
		if out.Get("include_total") == "" {
			out.Set("include_total", "true")
		}
		convertedPage := false
		if page := out.Get("page"); page != "" {
			out.Del("page")
			if n, err := strconv.Atoi(page); err == nil && n > 1 {
				out.Set("cursor", encodePageCursor(n))
				convertedPage = true
			}
		}
		if out.Get("q") == "" && out.Get("ids") == "" && out.Get("refs") == "" && out.Get("facets") == "" {
			if path == "/catalog/works/search" || convertedPage {
				out.Set("facets", "olang,tag_id")
			}
		}
	}
	// v2 folded v1's three calendar routes into one windowed face, and both
	// "announced" and "unknown" resolve to the SAME undated bucket there — so
	// 年内待定 and 发售日期未定 served identical rows. The year-known bucket is
	// selected by precision, not by a status.
	switch path {
	case "/catalog/calendar/pending":
		out.Set("precision", "year")
	case "/catalog/calendar/tba":
		out.Set("status", "unknown")
	}
	// v2's calendar answers with items and next_cursor only, so the month
	// header's 共 N 部 has no source unless the total is asked for.
	if strings.HasPrefix(path, "/catalog/calendar") && out.Get("include_total") == "" {
		out.Set("include_total", "true")
	}
	return out
}

func v2SearchObject(t string) string {
	switch t {
	case "labels", "label", "officials", "official":
		return "company"
	case "names", "name", "staff":
		return "credit_name"
	case "characters", "character":
		return "character"
	case "tags", "tag":
		return "tag"
	case "engines", "engine":
		return "engine"
	case "series":
		return "series"
	case "works", "work", "galgame":
		return "work"
	default:
		return t
	}
}

func encodePageCursor(page int) string {
	return "cur_" + base64.RawURLEncoding.EncodeToString([]byte(strconv.Itoa(page)))
}

// The sub-faces page by opaque cursor and drop `offset` silently, but their
// cursor is the next offset in base64 — verified against a live catalog, where
// cursor=cur_Mw skips exactly three rows and a limit=50 page answers cur_NTA to
// v1's next_offset=50. Reading it back is what keeps next_offset exact for a
// credits page, whose items are grouped by work and so never number the rows.
func encodeOffsetCursor(offset int) string {
	return "cur_" + base64.RawURLEncoding.EncodeToString([]byte(strconv.Itoa(offset)))
}

func decodeOffsetCursor(cursor string) (int, bool) {
	rest, ok := strings.CutPrefix(cursor, "cur_")
	if !ok {
		return 0, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(rest)
	if err != nil {
		return 0, false
	}
	offset, err := strconv.Atoi(string(raw))
	if err != nil || offset < 0 {
		return 0, false
	}
	return offset, true
}

// v2CatalogListInclude is what a browse row has to ask for to match the row v1
// answered with. Deliberately narrower than the detail vocabulary: the company
// index pages hundreds of rows and has never rendered an intro or a link.
var v2CatalogListInclude = map[string]string{
	"companies": "aliases,logo",
}

func v2ListEntity(v2Path string) string {
	rest, ok := strings.CutPrefix(v2Path, "/v2/catalog/")
	if !ok || strings.Contains(rest, "/") {
		return ""
	}
	return rest
}

// v2DetailEntity names the entity whose single-record face this path is, if it
// is one. /v2/catalog/works is the list; /v2/catalog/works/{id} is the detail;
// /v2/catalog/works/{id}/tags is a sub-face and keeps its own vocabulary.
func v2DetailEntity(v2Path string) (string, bool) {
	rest, ok := strings.CutPrefix(v2Path, "/v2/catalog/")
	if !ok {
		return "", false
	}
	parts := strings.Split(rest, "/")
	if len(parts) == 3 && parts[2] == "graph" {
		parts = parts[:2]
	}
	if len(parts) != 2 || parts[1] == "" {
		return "", false
	}
	if _, has := v2CatalogDetailInclude[parts[0]]; !has {
		return "", false
	}
	return parts[0], true
}

func v2HasSpoilerAxis(v2Path string) bool {
	rest, ok := strings.CutPrefix(v2Path, "/v2/catalog/")
	if !ok {
		return false
	}
	switch parts := strings.Split(rest, "/"); {
	case len(parts) == 2 && parts[0] == "characters":
		return true
	case len(parts) == 2 && parts[0] == "works":
		return true
	case len(parts) == 3 && parts[0] == "works" && parts[2] == "tags":
		return true
	}
	return false
}

func v2SpoilerCeiling(n int) string {
	switch {
	case n <= 0:
		return "none"
	case n == 1:
		return "minor"
	default:
		return "major"
	}
}
