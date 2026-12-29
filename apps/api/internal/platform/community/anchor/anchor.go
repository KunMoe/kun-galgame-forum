package anchor

import (
	"context"
	"log/slog"
	"strconv"
	"strings"

	"kun-galgame-api/internal/platform/community/anchor/sqlcgen"
	"kun-galgame-api/internal/platform/galgame/client"
	"kun-galgame-api/pkg/communityclient"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Ref is a comment wall's anchor as the community service reports it.
type Ref struct {
	Kind int32
	ID   string
}

// Target is the forum page that hosts a wall, ready to render as a result row.
type Target struct {
	Link  string
	Label string
	// Title is the game's name, and only ResolveNamed fills it: the galgame
	// table caches no title, because catalog owns the name.
	Title string
	// WorkID is set only for a site_game wall; the galgame comment surfaces
	// key off it.
	WorkID int
}

// site_resource packs the source into the anchor id as a prefix, because one
// anchor kind carries five different kinds of page.
var resourcePrefixes = map[string]struct {
	linkPrefix string
	label      string
}{
	"rating":   {"/galgame-rating/", "游戏评分"},
	"toolset":  {"/toolset/", "Gal 工具"},
	"resource": {"/galgame/resource/", "下载资源"},
	"quiz":     {"/galgame-quiz/", "游戏答题"},
	// /galgame-walkthrough/:id redirects to /galgame/:work/walkthrough/:id; the
	// anchor carries no work id.
	"walkthrough": {"/galgame-walkthrough/", "游戏攻略"},
}

// Resolver turns anchors back into links. A website wall is the one that needs
// the database: /website/:domain is keyed by the site's URL, not by its id.
type Resolver struct {
	q       *sqlcgen.Queries
	galgame *client.GalgameClient
}

func New(pool *pgxpool.Pool, galgame *client.GalgameClient) *Resolver {
	return &Resolver{q: sqlcgen.New(pool), galgame: galgame}
}

// Resolve maps every anchor it recognises. An anchor it does not — a catalog
// wall another site opened, a source this forum has since retired — is left out
// rather than linked to a page that would 404.
func (r *Resolver) Resolve(ctx context.Context, refs []Ref) map[Ref]Target {
	out := make(map[Ref]Target, len(refs))
	websiteIDs := make([]int, 0)
	websiteRefs := make(map[int][]Ref)

	for _, ref := range refs {
		if _, done := out[ref]; done {
			continue
		}
		switch ref.Kind {
		case communityclient.AnchorSiteGame:
			workID, err := strconv.Atoi(ref.ID)
			if err != nil || workID <= 0 {
				continue
			}
			out[ref] = Target{Link: "/galgame/" + ref.ID, Label: "Galgame", WorkID: workID}
		case communityclient.AnchorSiteResource:
			source, rawID, ok := strings.Cut(ref.ID, ":")
			id, err := strconv.Atoi(rawID)
			if !ok || err != nil || id <= 0 {
				continue
			}
			if source == "website" {
				if _, seen := websiteRefs[id]; !seen {
					websiteIDs = append(websiteIDs, id)
				}
				websiteRefs[id] = append(websiteRefs[id], ref)
				continue
			}
			page, known := resourcePrefixes[source]
			if !known {
				continue
			}
			out[ref] = Target{Link: page.linkPrefix + rawID, Label: page.label}
		case communityclient.AnchorCatalogFolder:
			if id, err := strconv.Atoi(ref.ID); err == nil && id > 0 {
				out[ref] = Target{Link: "/collection/" + ref.ID, Label: "收藏夹"}
			}
		}
	}

	for id, domain := range r.websiteDomains(ctx, websiteIDs) {
		for _, ref := range websiteRefs[id] {
			out[ref] = Target{Link: "/website/" + domain, Label: "网站"}
		}
	}
	return out
}

// OnHiddenWorks stays apart from Resolve: the notification poller drops, for
// good, a notification whose anchor Resolve leaves out.
func (r *Resolver) OnHiddenWorks(ctx context.Context, refs []Ref) (map[Ref]bool, error) {
	type key struct {
		source string
		id     int
	}
	ids := map[string][]int{"game": nil, "resource": nil, "rating": nil, "quiz": nil, "walkthrough": nil}
	byKey := map[key][]Ref{}
	for _, ref := range refs {
		var k key
		switch ref.Kind {
		case communityclient.AnchorSiteGame:
			k.source = "game"
			k.id, _ = strconv.Atoi(ref.ID)
		case communityclient.AnchorSiteResource:
			source, rawID, _ := strings.Cut(ref.ID, ":")
			k.source = source
			k.id, _ = strconv.Atoi(rawID)
		}
		if _, tied := ids[k.source]; !tied || k.id <= 0 {
			continue
		}
		if _, seen := byKey[k]; !seen {
			ids[k.source] = append(ids[k.source], k.id)
		}
		byKey[k] = append(byKey[k], ref)
	}
	out := map[Ref]bool{}
	if len(byKey) == 0 {
		return out, nil
	}
	rows, err := r.q.ListOnHiddenWorks(ctx, sqlcgen.ListOnHiddenWorksParams{
		Game: ids["game"], Resource: ids["resource"], Rating: ids["rating"], Quiz: ids["quiz"], Walkthrough: big(ids["walkthrough"]),
	})
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		for _, ref := range byKey[key{row.Source, int(row.ID)}] {
			out[ref] = true
		}
	}
	return out, nil
}

func (r *Resolver) websiteDomains(ctx context.Context, ids []int) map[int]string {
	if len(ids) == 0 {
		return nil
	}
	rows, err := r.q.ListWebsiteHosts(ctx, ids)
	if err != nil {
		slog.Warn("community anchors: website hosts not read", "error", err)
		return nil
	}
	domains := make(map[int]string, len(rows))
	for _, row := range rows {
		domains[row.ID] = row.URL
	}
	return domains
}

func big(ids []int) []int64 {
	out := make([]int64, len(ids))
	for i, id := range ids {
		out[i] = int64(id)
	}
	return out
}
