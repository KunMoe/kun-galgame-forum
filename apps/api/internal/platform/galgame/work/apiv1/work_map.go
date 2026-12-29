package apiv1

import (
	"cmp"
	"log/slog"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/galgame/client"
	entityapiv1 "kun-galgame-api/internal/platform/galgame/entity/apiv1"
	"kun-galgame-api/internal/platform/galgame/resourcevocab"
	"kun-galgame-api/internal/platform/galgame/workrepr"
)

const contributorMax = 50

var (
	coverSlots = map[string]bool{
		"main": true, "pkgfront": true, "dig": true, "pkgback": true,
		"pkgcontent": true, "pkgside": true, "pkgmed": true, "other": true,
	}
	attrRoles = map[string]bool{
		"developer": true, "publisher": true, "circle": true, "brand": true,
	}
	companyKinds = map[string]bool{
		"game_brand": true, "bunko": true, "publisher": true,
		"anime_studio": true, "doujin_circle": true, "group": true,
	}
	characterKinds = map[string]bool{
		"main": true, "secondary": true, "appears": true, "unknown": true,
	}
	spoilerLevels = []string{"none", "minor", "major"}
)

func spoilerOf(n int) string {
	if n >= 0 && n < len(spoilerLevels) {
		return spoilerLevels[n]
	}
	return spoilerLevels[len(spoilerLevels)-1]
}

func catalogTime(s string) repr.DateTime {
	if s == "" {
		return repr.Timestamp(time.Unix(0, 0).UTC())
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05Z", time.RFC3339Nano} {
		if t, err := time.Parse(layout, s); err == nil {
			return repr.Timestamp(t)
		}
	}
	return repr.Timestamp(time.Unix(0, 0).UTC())
}

func ContentRatingOf(rating string) string {
	switch rating {
	case "r18", "sensitive":
		return rating
	default:
		return "all_ages"
	}
}

func originalLanguageOf(olang string) *string {
	return workrepr.Lang(clientProductLocale(olang))
}

func clientProductLocale(olang string) string {
	tag := strings.ToLower(strings.TrimSpace(olang))
	switch {
	case tag == "":
		return ""
	case tag == "ja" || strings.HasPrefix(tag, "ja-"):
		return "ja-jp"
	case tag == "zh-hant" || strings.HasPrefix(tag, "zh-hant-") ||
		tag == "zh-tw" || tag == "zh-hk":
		return "zh-tw"
	case tag == "zh" || strings.HasPrefix(tag, "zh"):
		return "zh-cn"
	case tag == "en" || strings.HasPrefix(tag, "en-"):
		return "en-us"
	default:
		return olang
	}
}

func aliasesOf(d *client.CatalogWorkDetail, displayName string) []entityapiv1.AliasName {
	out := []entityapiv1.AliasName{}
	seen := map[string]bool{displayName: true, "": true}
	for _, t := range d.Titles {
		if seen[t.Title] || utf8.RuneCountInString(t.Title) > 512 {
			continue
		}
		seen[t.Title] = true
		out = append(out, entityapiv1.AliasName(t.Title))
		if len(out) >= 1000 {
			break
		}
	}
	return out
}

func linksOf(d *client.CatalogWorkDetail) []workrepr.CatalogLink {
	out := []workrepr.CatalogLink{}
	for _, l := range d.Links {
		out = workrepr.AppendLink(out, l)
	}
	return out
}

func externalRefsOf(d *client.CatalogWorkDetail) []WorkExternalRef {
	out := []WorkExternalRef{}
	for _, r := range d.Refs {
		site := strings.ToLower(r.Source)
		if r.ExternalID == "" || utf8.RuneCountInString(r.ExternalID) > 64 || !siteOK(site) {
			slog.Warn("work external refs: ref row dropped", "site", r.Source, "external_id", r.ExternalID)
			continue
		}
		out = append(out, WorkExternalRef{Site: site, ExternalID: r.ExternalID})
	}
	return out
}

func siteOK(site string) bool {
	if site == "" || len(site) > 64 {
		return false
	}
	first := site[0]
	if !((first >= 'a' && first <= 'z') || (first >= '0' && first <= '9')) {
		return false
	}
	for i := 1; i < len(site); i++ {
		c := site[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '-' {
			continue
		}
		return false
	}
	return true
}

// Catalog's work tags are source attachments, not canonical tags: two sources
// mapped onto one tag arrive as two rows, and work 59609 listed tag 947 twice.
// The merged row keeps the stricter spoiler and sexual flag of the two.
func tagsOf(d *client.CatalogWorkDetail, includeNSFW bool) []WorkTag {
	rows := d.Tags[:0:0]
	at := map[int64]int{}
	for _, t := range d.Tags {
		if t.CanonicalID == 0 || t.Tier == client.TagTierHidden {
			continue
		}
		if i, seen := at[t.CanonicalID]; seen {
			rows[i].Spoiler = max(rows[i].Spoiler, t.Spoiler)
			rows[i].Sexual = rows[i].Sexual || t.Sexual
			continue
		}
		at[t.CanonicalID] = len(rows)
		rows = append(rows, t)
	}
	out := []WorkTag{}
	for _, t := range rows {
		if t.Sexual && !includeNSFW {
			continue
		}
		kind := t.Kind
		if kind != "content" && kind != "meta" {
			if kind != "" {
				slog.Warn("work tags: unknown tag_kind taken as meta", "tag_id", t.CanonicalID, "tag_kind", kind)
			}
			kind = "meta"
		}
		name := workrepr.Name(cmp.Or(t.DisplayName, t.Name), "", client.LocalizedValues(t.Localized))
		out = append(out, WorkTag{
			Object: "tag", ID: repr.ID(int(t.CanonicalID)), CatalogName: name,
			TagKind: kind, IsSexual: t.Sexual, CatalogWorkCount: max(t.WorkCount, 0),
			Spoiler: spoilerOf(t.Spoiler),
		})
	}
	return out
}

func playtimesOf(d *client.CatalogWorkDetail) []WorkPlaytimeAggregate {
	out := []WorkPlaytimeAggregate{}
	for _, r := range d.Playtimes {
		site := strings.ToLower(r.Source)
		if !siteOK(site) {
			slog.Warn("work playtimes: row dropped", "site", r.Source)
			continue
		}
		out = append(out, WorkPlaytimeAggregate{Site: site, Minutes: max(r.Minutes, 0), VoteCount: max(r.VoteCount, 0)})
	}
	return out
}

func externalRatingsOf(d *client.CatalogWorkDetail) []WorkExternalRating {
	out := []WorkExternalRating{}
	for _, r := range d.Ratings {
		site := strings.ToLower(r.Source)
		if !siteOK(site) {
			slog.Warn("work external ratings: row dropped", "site", r.Source)
			continue
		}
		buckets := []WorkExternalRatingBucket{}
		for _, b := range r.Distribution {
			buckets = append(buckets, WorkExternalRatingBucket{Bucket: float64(b.Score), VoteCount: max(b.Count, 0)})
		}
		var stats *WorkExternalRatingStats
		if r.Stats != nil {
			stats = &WorkExternalRatingStats{
				Mean: r.Stats.Average, Stdev: r.Stats.Stdev,
				Lowest: r.Stats.Min, Highest: r.Stats.Max,
			}
		}
		out = append(out, WorkExternalRating{
			Object: "work_external_rating", Site: site, RatingValue: r.Score,
			VoteCount: max(r.VoteCount, 0), SourceRank: r.Rank, Buckets: buckets, Stats: stats,
		})
	}
	return out
}

func nextmoeRating(d *client.CatalogWorkDetail) (float64, int, bool) {
	for _, r := range d.Ratings {
		if r.Source == "nextmoe" && r.VoteCount > 0 {
			return math.Round(r.Score*10) / 10, r.VoteCount, true
		}
	}
	return 0, 0, false
}

func favoriteCountOf(d *client.CatalogWorkDetail) int {
	for _, r := range d.Popularity {
		if r.Source == "nextmoe" && r.Metric == "favorites" {
			return max(int(r.Value), 0)
		}
	}
	return 0
}

func resourceTypesOf(keys []string) []workrepr.ResourceType {
	present := map[string]bool{}
	for _, k := range keys {
		k = resourcevocab.CompatType(k)
		for _, v := range resourcevocab.TypeKeys {
			if k == v {
				present[k] = true
				break
			}
		}
	}
	out := make([]workrepr.ResourceType, 0, len(present))
	for _, k := range resourcevocab.TypeKeys {
		if present[k] {
			out = append(out, workrepr.ResourceType(k))
		}
	}
	return out
}
