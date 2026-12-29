package app

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"kun-galgame-api/internal/infrastructure/database/testdb"
	"kun-galgame-api/internal/platform/galgame"
	"kun-galgame-api/internal/platform/galgame/client"
	"kun-galgame-api/internal/platform/trust/gate"
	legacyErrors "kun-galgame-api/pkg/errors"
	"kun-galgame-api/pkg/linkcheck"
)

const (
	g3HiddenA = 930004101
	g3HiddenB = 930004102

	g3ResTied    = 930004201
	g3ResMain    = 930004210
	g3ResExpired = 930004211
	g3ResCount0  = 930004212
	g3ResNSFW    = 930004213
	g3ResBanned  = 930004214
	g3ResGone    = 930004299

	g3WorkSFW     = 943000001
	g3WorkNSFW    = 943000002
	g3WorkUnpub   = 943000003
	g3WorkBanned  = 943000004
	g3WorkHidden  = 943000005
	g3WorkNoLocal = 943000006
	g3WorkCount0  = 943000007
	g3WorkEnglish = 943000008
	g3WorkDoujin  = 943000009
	g3WorkMiss    = 943000099

	g3SecretURL = "https://example.invalid/secret-dl-aaaa"
	g3OtherURL  = "https://pan.example.invalid/file"
)

type resourceFix struct {
	*writeFix
	cat    *fakeCatalog
	claim  *fakeClaim
	shares *fakeShare
}

type fakeClaim struct {
	n   atomic.Int32
	err *legacyErrors.AppError
}

func (f *fakeClaim) call(_ context.Context, _ string, _ int64) *legacyErrors.AppError {
	f.n.Add(1)
	return f.err
}

type fakeShare struct {
	status linkcheck.Status
	byURL  map[string]linkcheck.Status
	asked  []string
}

func (f *fakeShare) CheckEach(_ context.Context, urls []string, _ string) []linkcheck.Status {
	out := make([]linkcheck.Status, len(urls))
	for i, u := range urls {
		f.asked = append(f.asked, u)
		out[i] = f.status
		if st, ok := f.byURL[u]; ok {
			out[i] = st
		}
	}
	return out
}

func newResourceFix(t *testing.T, checker gate.Checker) *resourceFix {
	t.Helper()
	f := newWriteFix(t, checker)
	f.alice(t)
	f.putSession(t, "sess-banned", w3UserBanned)
	f.putSession(t, "sess-grant", w3UserGrant)
	f.addOAuthUser(g3HiddenA, "hidden-a", 1, nil)
	f.addOAuthUser(g3HiddenB, "hidden-b", 1, nil)
	cat := newResourceCatalog(t)
	claim := &fakeClaim{}
	shares := &fakeShare{status: linkcheck.StatusDead}
	f.ResourceCatalog = cat
	f.ResourceClaim = claim.call
	f.ResourceChecker = shares
	f.Galgame = galgame.New(galgame.Deps{
		Works: cat, Users: f.UserClient, Award: f.recordAward, Pool: f.db, Redis: f.rdb, CDN: geCDN,
	})
	f.Fiber = newFiber()
	f.setupRoutes()
	f.spec = newSpecConformance(t)
	rf := &resourceFix{writeFix: f, cat: cat, claim: claim, shares: shares}
	rf.cleanupResources(t)
	t.Cleanup(func() { rf.cleanupResources(t) })
	rf.seedResources(t)
	return rf
}

func resourceHiddenJSON(id int, name string) string {
	return fmt.Sprintf(`{"id":%d,"display_name":%q,"latin":%q,
		"localized":{"zh-Hans":{"value":%q,"machine":true}},
		"content_rating":"all_ages","content_limit":"sfw","release_date":"2026-01-01",
		"claim":{"site":"kungal","site_work_id":%d,"state":"hidden","content_limit":"sfw"},
		"cover_slots":{"portrait":{"url":%q,"width":256,"height":361,"thumbhash":"pUgK"}}}`,
		id, name, name, name+"（中）", id, geImageURL(id))
}

const doujinGameJSON = `{"refs":[{"source":"bangumi","external_id":"555517"}],
	"tags":[{"name":"RPG","source":"bangumi","canonical_id":732,"tier":"core","kind":"meta"}]}`

func newResourceCatalog(t *testing.T) *fakeCatalog {
	t.Helper()
	cat := &fakeCatalog{
		rows: map[int]client.CatalogWorkListItem{},
		works: []geWork{
			{id: g3WorkSFW, name: "AlphaRes", limit: "sfw", rating: "all_ages"},
			{id: g3WorkNSFW, name: "BetaNSFWRes", limit: "nsfw", rating: "r18"},
			{id: g3WorkUnpub, name: "GammaUnpub", limit: "sfw", rating: "all_ages"},
			{id: g3WorkBanned, name: "DeltaBanned", limit: "sfw", rating: "all_ages"},
			{id: g3WorkNoLocal, name: "EpsilonGhost", limit: "sfw", rating: "all_ages"},
			{id: g3WorkCount0, name: "ZetaCount", limit: "sfw", rating: "all_ages"},
			{id: g3WorkEnglish, name: "EtaEnglish", limit: "sfw", rating: "all_ages", olang: "en"},
		},
	}
	for _, w := range cat.works {
		var row client.CatalogWorkListItem
		decodeInto(t, geRowJSON(w), &row)
		cat.rows[w.id] = row
	}
	var doujin client.CatalogWorkListItem
	decodeInto(t, geRowJSON(geWork{id: g3WorkDoujin, name: "ThetaRPG", limit: "nsfw", rating: "r18"}), &doujin)
	decodeInto(t, doujinGameJSON, &doujin)
	cat.rows[g3WorkDoujin] = doujin
	var hidden client.CatalogWorkListItem
	decodeInto(t, resourceHiddenJSON(g3WorkHidden, "HiddenRes"), &hidden)
	cat.rows[g3WorkHidden] = hidden
	cat.works = append(cat.works, geWork{id: g3WorkHidden, name: "HiddenRes", limit: "sfw", rating: "all_ages"})
	return cat
}

func (f *resourceFix) cleanupResources(t *testing.T) {
	t.Helper()
	for _, q := range []string{
		`DELETE FROM message WHERE link LIKE '/galgame/943000%' OR sender_id IN (930004101, 930004102) OR receiver_id IN (930004101, 930004102)`,
		`DELETE FROM galgame_resource_like WHERE galgame_resource_id BETWEEN 930004201 AND 930004299 OR user_id BETWEEN 930000001 AND 930004199`,
		`DELETE FROM galgame_resource_link WHERE galgame_resource_id BETWEEN 930004201 AND 930004299`,
		`DELETE FROM galgame_resource_deletion WHERE resource_id BETWEEN 930004201 AND 930004299`,
		`DELETE FROM galgame_resource WHERE id BETWEEN 930004201 AND 930004299 OR work_id BETWEEN 943000001 AND 943000099 OR user_id BETWEEN 930004101 AND 930004199`,
		`DELETE FROM galgame WHERE id BETWEEN 943000001 AND 943000099`,
		`DELETE FROM kungal_user_state WHERE user_id IN (930004101, 930004102)`,
	} {
		testdb.Exec(t, f.db, q)
	}
}

func (f *resourceFix) seedResources(t *testing.T) {
	t.Helper()
	run := func(q string, args ...any) {
		t.Helper()
		testdb.Exec(t, f.db, q, args...)
	}
	base := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	tied := time.Date(2026, 9, 10, 8, 0, 0, 0, time.UTC)
	run(`INSERT INTO kungal_user_state (user_id, moemoepoint, created, updated) VALUES ($1, 7, $2, $3), ($4, 7, $5, $6)
		ON CONFLICT (user_id) DO NOTHING`, g3HiddenA, base, base, g3HiddenB, base, base)
	run(`INSERT INTO galgame (id, view, created, updated, published, content_limit, resource_update_time, resource_count, resource_publish_banned)
		VALUES ($1, 0, $2, $3, true, 'sfw', $4, 8, false),
		       ($5, 0, $6, $7, true, 'nsfw', $8, 1, false),
		       ($9, 0, $10, $11, false, 'sfw', $12, 0, false),
		       ($13, 0, $14, $15, true, 'sfw', $16, 1, true),
		       ($17, 0, $18, $19, true, 'sfw', $20, 0, false)`,
		g3WorkSFW, base, base, base,
		g3WorkNSFW, base, base, base,
		g3WorkUnpub, base, base, base,
		g3WorkBanned, base, base, base,
		g3WorkCount0, base, base, base)

	authors := []int{w3UserAlice, w3UserBob, w3UserOther, w3UserGrant, w3UserStaff, g3HiddenA, g3HiddenB}
	note := "tied note seed"
	for i := 0; i < 7; i++ {
		id := g3ResTied + i
		run(`INSERT INTO galgame_resource (id, type, language, platform, title, version_label, languages, platforms, runtimes, size, code, password, note, status, work_id, user_id, like_count, comment_count, view, download, provider_name, created, updated)
			VALUES ($1, 'game', 'zh-cn', 'windows', '', '', '["zh-cn"]'::jsonb, '["win"]'::jsonb, '["native-win"]'::jsonb, '1 GB', '', '', $2, 0, $3, $4, 0, 0, 0, 0, '[]'::jsonb, $5, $6)`,
			id, note, g3WorkSFW, authors[i], tied, tied)
	}

	run(`INSERT INTO galgame_resource (id, type, language, platform, title, version_label, languages, platforms, runtimes, size, code, password, note, status, work_id, user_id, like_count, comment_count, view, download, provider_name, created, updated)
		VALUES ($1, 'game', 'zh-cn', 'windows', 'Main pack', '官方最新', '["zh-cn"]'::jsonb, '["win"]'::jsonb, '["native-win"]'::jsonb, '2.5 GB', 'abcd', 'zip', 'A **note**', 0, $2, $3, 0, 0, 3, 1, '["Example"]'::jsonb, $4, $5)`,
		g3ResMain, g3WorkSFW, w3UserAlice, base.Add(time.Hour), base)
	run(`INSERT INTO galgame_resource_link (url, galgame_resource_id, created, updated) VALUES ($1, $2, $3, $4), ($5, $6, $7, $8)`,
		g3SecretURL, g3ResMain, base, base, g3OtherURL, g3ResMain, base, base)

	run(`INSERT INTO galgame_resource (id, type, language, platform, title, version_label, languages, platforms, runtimes, size, code, password, note, status, work_id, user_id, like_count, comment_count, view, download, provider_name, created, updated)
		VALUES ($1, 'game', 'zh-cn', 'windows', '', '', '["zh-cn"]'::jsonb, '["win"]'::jsonb, '["native-win"]'::jsonb, '1 GB', '', '', 'expired pack', 1, $2, $3, 0, 0, 0, 0, '[]'::jsonb, $4, $5)`,
		g3ResExpired, g3WorkSFW, w3UserBob, base, base)
	run(`INSERT INTO galgame_resource_link (url, galgame_resource_id, created, updated) VALUES ($1, $2, $3, $4)`,
		"https://dead.example.invalid/x", g3ResExpired, base, base)

	run(`INSERT INTO galgame_resource (id, type, language, platform, title, version_label, languages, platforms, runtimes, size, code, password, note, status, work_id, user_id, like_count, comment_count, view, download, provider_name, created, updated)
		VALUES ($1, 'game', 'zh-cn', 'windows', '', '', '["zh-cn"]'::jsonb, '["win"]'::jsonb, '["native-win"]'::jsonb, '1 GB', '', '', 'count zero', 0, $2, $3, 0, 0, 0, 0, '[]'::jsonb, $4, $5)`,
		g3ResCount0, g3WorkCount0, w3UserOther, base, base)

	run(`INSERT INTO galgame_resource (id, type, language, platform, title, version_label, languages, platforms, runtimes, size, code, password, note, status, work_id, user_id, like_count, comment_count, view, download, provider_name, created, updated)
		VALUES ($1, 'game', 'zh-cn', 'windows', '', '', '["zh-cn"]'::jsonb, '["win"]'::jsonb, '["native-win"]'::jsonb, '1 GB', '', '', 'nsfw pack', 0, $2, $3, 0, 0, 0, 0, '[]'::jsonb, $4, $5)`,
		g3ResNSFW, g3WorkNSFW, w3UserBob, base, base)

	run(`INSERT INTO galgame_resource (id, type, language, platform, title, version_label, languages, platforms, runtimes, size, code, password, note, status, work_id, user_id, like_count, comment_count, view, download, provider_name, created, updated)
		VALUES ($1, 'game', 'zh-cn', 'windows', '', '', '["zh-cn"]'::jsonb, '["win"]'::jsonb, '["native-win"]'::jsonb, '1 GB', '', '', 'banned work pack', 0, $2, $3, 0, 0, 0, 0, '[]'::jsonb, $4, $5)`,
		g3ResBanned, g3WorkBanned, w3UserGrant, base, base)
}

func (f *resourceFix) rs(t *testing.T, method, rawURL, spec, session, idem string, payload any) (*http.Response, map[string]any) {
	t.Helper()
	return f.ts(t, method, rawURL, spec, session, idem, payload)
}

func (f *resourceFix) walkResources(t *testing.T, query string, limit int) []string {
	t.Helper()
	var got []string
	for page := 1; page <= 40; page++ {
		url := fmt.Sprintf("/api/v1/galgame-resources?page=%d&limit=%d%s", page, limit, query)
		resp, body := f.rs(t, http.MethodGet, url, "/galgame-resources", "", "", nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("walk %s: %d %+v", url, resp.StatusCode, body)
		}
		ids := adminItemIDs(body)
		got = append(got, ids...)
		if len(ids) < limit {
			return got
		}
	}
	t.Fatal("walk did not end")
	return nil
}

func createResourceBody(extra map[string]any) map[string]any {
	body := map[string]any{
		"resource_type":      "game",
		"resource_languages": []string{"zh-cn"},
		"resource_platforms": []string{"win"},
		"resource_runtimes":  []string{"native-win"},
		"size":               "1.5 GB",
		"download_urls":      []string{"https://cdn.example.invalid/a"},
	}
	for k, v := range extra {
		body[k] = v
	}
	return body
}

func renderableResourceAuthorsSQL() string {
	return strconv.Itoa(w3UserAlice) + "," + strconv.Itoa(w3UserBob) + "," +
		strconv.Itoa(w3UserOther) + "," + strconv.Itoa(w3UserGrant) + "," + strconv.Itoa(w3UserStaff)
}
