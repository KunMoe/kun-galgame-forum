package apiv1

import (
	"log/slog"
	"strings"

	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/galgame/client"
	"kun-galgame-api/internal/platform/galgame/workrepr"
	"kun-galgame-api/pkg/catalogclient"
)

func coverSlotOf(kind string) string {
	k := strings.ToLower(kind)
	if coverSlots[k] {
		return k
	}
	return "other"
}

func coversOf(d *client.CatalogWorkDetail, cdn string, tallies []catalogclient.CoverTally, includeNSFW bool) []WorkCover {
	byHash := map[string]catalogclient.CoverTally{}
	for _, t := range tallies {
		if t.ImageHash != "" {
			byHash[t.ImageHash] = t
		}
	}
	out := []WorkCover{}
	for i, c := range d.Covers {
		if i > 9999 {
			slog.Warn("work covers: sort_order above 9999, row dropped", "index", i)
			continue
		}
		if !includeNSFW && !workrepr.IsSafeArt(c.Sexual) {
			continue
		}
		hash := c.Hash
		if hash == "" {
			hash = hashFromURL(c.URL)
		}
		img := workrepr.ImageFromURL(cdn, c.URL, c.Width, c.Height, c.Thumbhash, c.Sexual)
		site := strings.ToLower(c.Source)
		if img == nil || !siteOK(site) {
			slog.Warn("work covers: cover row dropped", "index", i, "site", c.Source, "has_image", img != nil)
			continue
		}
		item := WorkCover{
			Object: "work_cover", Image: img, CoverSlot: coverSlotOf(c.Kind),
			Site: site, SortOrder: i,
		}
		id := c.ID
		if t, ok := byHash[hash]; ok {
			if id <= 0 {
				id = t.ID
			}
			item.VoteCount = max(t.VoteCount, 0)
		}
		if id <= 0 {
			slog.Warn("work covers: cover row has no id, row dropped", "index", i)
			continue
		}
		item.ID = repr.ID(int(id))
		out = append(out, item)
	}
	return out
}

func screenshotsOf(d *client.CatalogWorkDetail, cdn string, includeNSFW bool) []WorkScreenshot {
	out := []WorkScreenshot{}
	for i, sh := range d.Screenshots {
		if i > 9999 {
			slog.Warn("work screenshots: sort_order above 9999, row dropped", "index", i)
			continue
		}
		if !includeNSFW && !workrepr.IsSafeArt(sh.Sexual) {
			continue
		}
		img := workrepr.ImageFromURL(cdn, sh.URL, sh.Width, sh.Height, sh.Thumbhash, sh.Sexual)
		site := strings.ToLower(sh.Source)
		if img == nil || !siteOK(site) {
			slog.Warn("work screenshots: screenshot row dropped", "index", i, "site", sh.Source, "has_image", img != nil)
			continue
		}
		caption := sh.Caption
		if r := []rune(caption); len(r) > 2048 {
			caption = string(r[:2048])
		}
		out = append(out, WorkScreenshot{
			Object: "work_screenshot", Image: img, Caption: caption, Site: site, SortOrder: i,
		})
	}
	return out
}

func hashFromURL(u string) string {
	if u == "" {
		return ""
	}
	base := u
	if i := strings.LastIndexByte(base, '/'); i >= 0 {
		base = base[i+1:]
	}
	return strings.TrimSuffix(base, ".webp")
}
