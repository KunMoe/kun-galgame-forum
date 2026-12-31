package app

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"kun-galgame-api/internal/infrastructure/httpapi/apitest"
	"kun-galgame-api/internal/platform/galgame"
	"kun-galgame-api/internal/platform/galgame/client"
	legacyErrors "kun-galgame-api/pkg/errors"
	"kun-galgame-api/pkg/moyuclient"
	"kun-galgame-api/pkg/userclient"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

const (
	moyuWorkID     = 61311
	moyuPublisher  = 910000101
	moyuDeparted   = 910000102
	moyuAvatarHash = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
	moyuSpecPath   = "/works/{work_id}/moyu-patches"
	moyuResource   = `{"object":"patch_resource","id":"10464","patch_id":"61311","name":"AI patch",
		"storage":"s3","size":"1.2 GB","model_name":"Sakura","note":"","type":["ai"],"language":["zh-Hans"],
		"platform":["windows"],"download_count":3,"web_url":"https://www.moyu.moe/resource/10464",
		"updated_at":"2026-09-01T00:00:00Z",
		"publisher":{"object":"user","id":"910000101","name":"moyu-name","avatar_url":""}}`
	moyuPatchesPage = `{"object":"list","next_cursor":null,"total":null,"items":[
		{"object":"patch","id":"61311","vndb_id":"v4145","catalog_work_id":"61311",
		 "web_url":"https://www.moyu.moe/galgame/61311","resources":[
			{"object":"patch_resource","id":"10463","patch_id":"61311","name":"",
			 "storage":"s3","size":"0.571 MB","hash":"","model_name":"","localization_group_name":"",
			 "note":"","type":["manual","image"],"language":["zh-Hans"],"platform":["windows"],
			 "download_count":12,"like_count":0,"web_url":"https://www.moyu.moe/resource/10463",
			 "created_at":"2025-11-02T09:14:33Z","updated_at":"2026-08-29T02:51:07Z",
			 "publisher":{"object":"user","id":"910000101","name":"moyu-name","avatar_url":"https://moyu/a.webp"}},
			{"object":"patch_resource","id":"10464","patch_id":"61311","name":"AI patch",
			 "storage":"user","size":"1.2 GB","hash":"","model_name":"Sakura","localization_group_name":"",
			 "note":"**read me**","type":["ai"],"language":["zh-Hans","zh-Hant"],"platform":["windows","android"],
			 "download_count":3,"like_count":1,"web_url":"https://www.moyu.moe/resource/10464",
			 "created_at":"2025-11-02T09:14:33Z","updated_at":"2026-09-01T00:00:00Z",
			 "publisher":{"object":"user","id":"910000102","name":"","avatar_url":""}}]}]}`
)

type fakeWorks struct{ err *legacyErrors.AppError }

func (f fakeWorks) CatalogWorkExists(_ context.Context, workID int) (bool, *legacyErrors.AppError) {
	if f.err != nil {
		return false, f.err
	}
	return workID == moyuWorkID, nil
}

func (f fakeWorks) CatalogRowsByWorkIDs(_ context.Context, ids []int, _, _ string) (map[int]client.CatalogWorkListItem, *legacyErrors.AppError) {
	if f.err != nil {
		return nil, f.err
	}
	out := map[int]client.CatalogWorkListItem{}
	for _, id := range ids {
		if id == moyuWorkID {
			out[id] = client.CatalogWorkListItem{ID: int64(id), DisplayName: "moyu-work", ContentLimit: "sfw"}
		}
	}
	return out, nil
}

type fakeUsers struct{}

func (fakeUsers) Users(_ context.Context, ids []int) (map[int]userclient.User, error) {
	out := map[int]userclient.User{}
	for _, id := range ids {
		if id == moyuPublisher {
			out[id] = userclient.User{ID: id, Name: "forum-name", AvatarImageHash: moyuAvatarHash}
		}
	}
	return out, nil
}

type moyuFix struct {
	app      *App
	spec     *specConformance
	upstream atomic.Int32
	status   atomic.Int32
	gotQuery atomic.Value
	file     atomic.Value
}

func newMoyuFix(t *testing.T, works fakeWorks, apiKey string) *moyuFix {
	t.Helper()
	f := &moyuFix{}
	f.status.Store(http.StatusOK)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.upstream.Add(1)
		f.gotQuery.Store(r.URL.RawQuery)
		if code := int(f.status.Load()); code != http.StatusOK {
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(code)
			_, _ = io.WriteString(w, `{"status":429,"code":"RATE_LIMITED","detail":"slow down"}`)
			return
		}
		if file, _ := f.file.Load().(string); r.URL.Path == "/v2/moyu/resources/10463/file" && file != "" {
			_, _ = io.WriteString(w, file)
			return
		}
		if r.URL.Path == "/v2/moyu/resources/10464" {
			_, _ = io.WriteString(w, moyuResource)
			return
		}
		if r.URL.Path != "/v2/moyu/patches" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = io.WriteString(w, moyuPatchesPage)
	}))
	t.Cleanup(srv.Close)

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr(), MaxRetries: 0})
	t.Cleanup(func() { _ = rdb.Close() })

	moyu := moyuclient.New(moyuclient.Config{BaseURL: srv.URL, APIKey: apiKey})
	f.app = &App{
		Config:  testConfig(),
		Redis:   rdb,
		Galgame: galgame.New(galgame.Deps{Works: works, Users: fakeUsers{}, Moyu: moyu, Redis: rdb, CDN: "https://image.test.example"}),
	}
	f.app.setupRoutes()
	f.spec = newSpecConformance(t)
	return f
}

func (f *moyuFix) get(t *testing.T, workID string) (*http.Response, []byte) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/works/"+workID+"/moyu-patches", nil)
	resp := apitest.Do(f.app.Handler, req)
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	f.spec.check(t, http.MethodGet, moyuSpecPath, resp, body)
	return resp, body
}

func problemCode(t *testing.T, body []byte) string {
	t.Helper()
	var p struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(body, &p); err != nil {
		t.Fatalf("problem body: %v\n%s", err, body)
	}
	return p.Code
}

func TestV1GalgameMoyuPatches(t *testing.T) {
	f := newMoyuFix(t, fakeWorks{}, "nmk_live_test")

	resp, body := f.get(t, "61311")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d: %s", resp.StatusCode, body)
	}
	if q, _ := f.gotQuery.Load().(string); q != "include=resources%2Cpublisher&nsfw=true&refs=catalog%3A61311" {
		t.Errorf("upstream query = %q", q)
	}

	var list struct {
		Object string `json:"object"`
		Items  []struct {
			ID        string `json:"id"`
			WebURL    string `json:"web_url"`
			Resources []struct {
				ID           string   `json:"id"`
				Name         *string  `json:"name"`
				Storage      string   `json:"storage"`
				ModelName    *string  `json:"model_name"`
				NoteMarkdown *string  `json:"note_markdown"`
				Types        []string `json:"types"`
				Publisher    struct {
					ID     string  `json:"id"`
					Name   *string `json:"name"`
					Avatar *struct {
						Hash string `json:"hash"`
					} `json:"avatar"`
				} `json:"publisher"`
			} `json:"resources"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body, &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 1 || len(list.Items[0].Resources) != 2 {
		t.Fatalf("items = %s", body)
	}
	first, second := list.Items[0].Resources[0], list.Items[0].Resources[1]
	if first.Name != nil || first.ModelName != nil || first.NoteMarkdown != nil {
		t.Errorf("empty upstream strings must be null: %s", body)
	}
	if len(first.Types) != 2 || first.Types[1] != "image" {
		t.Errorf("an upstream token outside the known set must pass through: %v", first.Types)
	}
	if first.Publisher.Name == nil || *first.Publisher.Name != "forum-name" ||
		first.Publisher.Avatar == nil || first.Publisher.Avatar.Hash != moyuAvatarHash {
		t.Errorf("publisher must come from this forum's account service: %+v", first.Publisher)
	}
	if second.Publisher.ID != "910000102" || second.Publisher.Name != nil {
		t.Errorf("a departed publisher keeps its id and a null name: %+v", second.Publisher)
	}
	if second.NoteMarkdown == nil || *second.NoteMarkdown != "**read me**" {
		t.Errorf("note_markdown = %v", second.NoteMarkdown)
	}

	f.get(t, "61311")
	if n := f.upstream.Load(); n != 1 {
		t.Errorf("upstream calls = %d, want 1: the second read must come from the cache", n)
	}
}

func TestV1GalgameMoyuPatchesErrors(t *testing.T) {
	t.Run("unknown galgame", func(t *testing.T) {
		f := newMoyuFix(t, fakeWorks{}, "nmk_live_test")
		resp, body := f.get(t, "999")
		if resp.StatusCode != http.StatusNotFound || problemCode(t, body) != "NOT_FOUND" {
			t.Errorf("status %d: %s", resp.StatusCode, body)
		}
	})
	t.Run("malformed id", func(t *testing.T) {
		f := newMoyuFix(t, fakeWorks{}, "nmk_live_test")
		resp, body := f.get(t, "0")
		if resp.StatusCode != http.StatusBadRequest || problemCode(t, body) != "INVALID_PARAMETER" {
			t.Errorf("status %d: %s", resp.StatusCode, body)
		}
	})
	t.Run("moyu refuses", func(t *testing.T) {
		f := newMoyuFix(t, fakeWorks{}, "nmk_live_test")
		f.status.Store(http.StatusTooManyRequests)
		resp, body := f.get(t, "61311")
		if resp.StatusCode != http.StatusServiceUnavailable || problemCode(t, body) != "SERVICE_UNAVAILABLE" {
			t.Errorf("status %d: %s", resp.StatusCode, body)
		}
		f.status.Store(http.StatusOK)
		if resp, _ := f.get(t, "61311"); resp.StatusCode != http.StatusOK {
			t.Errorf("a refusal must not be cached, got %d", resp.StatusCode)
		}
	})
	t.Run("no key", func(t *testing.T) {
		f := newMoyuFix(t, fakeWorks{}, "")
		resp, body := f.get(t, "61311")
		if resp.StatusCode != http.StatusServiceUnavailable || problemCode(t, body) != "SERVICE_UNAVAILABLE" {
			t.Errorf("status %d: %s", resp.StatusCode, body)
		}
		if n := f.upstream.Load(); n != 0 {
			t.Errorf("upstream calls = %d without a key", n)
		}
	})
	t.Run("catalog down", func(t *testing.T) {
		f := newMoyuFix(t, fakeWorks{err: legacyErrors.ErrInternal("catalog down")}, "nmk_live_test")
		resp, body := f.get(t, "61311")
		if resp.StatusCode != http.StatusServiceUnavailable || problemCode(t, body) != "SERVICE_UNAVAILABLE" {
			t.Errorf("status %d: %s", resp.StatusCode, body)
		}
	})
}

func (f *moyuFix) download(t *testing.T, resourceID string) (*http.Response, []byte) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/moyu-patch-resources/"+resourceID+"/downloads", nil)
	resp := apitest.Do(f.app.Handler, req)
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	f.spec.check(t, http.MethodPost, "/moyu-patch-resources/{resource_id}/downloads", resp, body)
	return resp, body
}

func TestV1MoyuPatchResource(t *testing.T) {
	f := newMoyuFix(t, fakeWorks{}, "nmk_live_test")
	ask := func(t *testing.T, resourceID string) (*http.Response, []byte) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/moyu-patch-resources/"+resourceID, nil)
		resp := apitest.Do(f.app.Handler, req)
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		f.spec.check(t, http.MethodGet, "/moyu-patch-resources/{resource_id}", resp, body)
		return resp, body
	}

	resp, body := ask(t, "10464")
	var got struct {
		ID        string `json:"id"`
		ModelName string `json:"model_name"`
		Publisher struct {
			Name string `json:"name"`
		} `json:"publisher"`
	}
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || got.ID != "10464" || got.ModelName != "Sakura" || got.Publisher.Name != "forum-name" {
		t.Errorf("status %d: %s", resp.StatusCode, body)
	}
	if q, _ := f.gotQuery.Load().(string); q != "include=publisher" {
		t.Errorf("upstream query = %q", q)
	}

	if resp, body := ask(t, "10465"); resp.StatusCode != http.StatusNotFound || problemCode(t, body) != "NOT_FOUND" {
		t.Errorf("status %d: %s", resp.StatusCode, body)
	}
	f.status.Store(http.StatusTooManyRequests)
	if resp, body := ask(t, "10464"); resp.StatusCode != http.StatusServiceUnavailable || problemCode(t, body) != "SERVICE_UNAVAILABLE" {
		t.Errorf("status %d: %s", resp.StatusCode, body)
	}
}

func TestV1MoyuPatchDownload(t *testing.T) {
	const (
		plain  = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
		repack = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	)
	type download struct {
		ResourceID      string  `json:"resource_id"`
		URL             string  `json:"url"`
		Bytes           int64   `json:"bytes"`
		ChecksumBlake3  *string `json:"checksum_blake3"`
		IsPlainZip      bool    `json:"is_plain_zip"`
		ArchivePassword string  `json:"archive_password"`
	}
	ask := func(t *testing.T, file string) download {
		t.Helper()
		f := newMoyuFix(t, fakeWorks{}, "nmk_live_test")
		f.file.Store(file)
		resp, body := f.download(t, "10463")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status %d: %s", resp.StatusCode, body)
		}
		var got download
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatal(err)
		}
		return got
	}

	t.Run("a normalized file is given as it is", func(t *testing.T) {
		got := ask(t, `{"object":"patch_resource_file","resource_id":"10463","download_url":"https://files/a.zip","filename":"a.rar","bytes":7,"blake3":"`+plain+`","password":"","normalized":true,"repack":null}`)
		if got.ResourceID != "10463" || got.URL != "https://files/a.zip" || got.Bytes != 7 || !got.IsPlainZip || got.ArchivePassword != "" ||
			got.ChecksumBlake3 == nil || *got.ChecksumBlake3 != plain {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("a repack stands in for the publisher's archive", func(t *testing.T) {
		got := ask(t, `{"object":"patch_resource_file","resource_id":"10463","download_url":"https://files/a.rar","filename":"a.rar","bytes":7,"blake3":"`+plain+`","password":"pw","normalized":false,"repack":{"download_url":"https://files/b.zip","bytes":9,"blake3":"`+repack+`"}}`)
		if got.URL != "https://files/b.zip" || got.Bytes != 9 || !got.IsPlainZip || got.ArchivePassword != "" ||
			got.ChecksumBlake3 == nil || *got.ChecksumBlake3 != repack {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("a fresh upload comes with its password", func(t *testing.T) {
		got := ask(t, `{"object":"patch_resource_file","resource_id":"10463","download_url":"https://files/a.rar","filename":"a.rar","bytes":7,"blake3":"","password":"pw","normalized":false,"repack":null}`)
		if got.URL != "https://files/a.rar" || got.IsPlainZip || got.ChecksumBlake3 != nil ||
			got.ArchivePassword != "pw" {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("no file on moyu", func(t *testing.T) {
		f := newMoyuFix(t, fakeWorks{}, "nmk_live_test")
		resp, body := f.download(t, "10464")
		if resp.StatusCode != http.StatusNotFound || problemCode(t, body) != "NOT_FOUND" {
			t.Errorf("status %d: %s", resp.StatusCode, body)
		}
	})
	t.Run("a key without the scope", func(t *testing.T) {
		f := newMoyuFix(t, fakeWorks{}, "nmk_live_test")
		f.status.Store(http.StatusForbidden)
		resp, body := f.download(t, "10463")
		if resp.StatusCode != http.StatusServiceUnavailable || problemCode(t, body) != "SERVICE_UNAVAILABLE" {
			t.Errorf("status %d: %s", resp.StatusCode, body)
		}
	})
}
