package app

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/pkg/config"

	"github.com/danielgtaylor/huma/v2"
)

var updateGolden = flag.Bool("update-routes", false, "rewrite testdata/routes.golden")

const goldenPath = "testdata/routes.golden"

func boot(t *testing.T) *App {
	t.Helper()
	a := &App{Config: testConfig()}
	a.setupRoutes()
	return a
}

type route struct {
	method, path string
	// guard is the identity tier of an operation, or "mounted" for a route the
	// document does not know.
	guard string
}

func (r route) String() string { return fmt.Sprintf("%-6s %-60s %s", r.method, r.path, r.guard) }

func routesOf(t *testing.T, a *App) []route {
	t.Helper()
	routes := make([]route, 0, len(a.routes))
	for _, pattern := range a.routes {
		method, path, ok := strings.Cut(pattern, " ")
		if !ok {
			method, path = "", pattern
		}
		r := route{method: method, path: path, guard: "mounted"}
		if op := httpapi.OperationAt(a.APIv1, method, path); op != nil {
			r.guard = string(httpapi.TierFromOp(op))
		}
		routes = append(routes, r)
	}
	if len(routes) == 0 {
		t.Fatal("no routes registered")
	}
	return routes
}

func TestRouteManifest(t *testing.T) {
	lines := make([]string, 0, 512)
	for _, r := range routesOf(t, boot(t)) {
		lines = append(lines, r.String())
	}
	slices.Sort(lines)
	got := strings.Join(lines, "\n") + "\n"

	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(goldenPath), 0o755); err != nil {
			t.Fatalf("mkdir testdata: %v", err)
		}
		if err := os.WriteFile(goldenPath, []byte(got), 0o644); err != nil {
			t.Fatalf("write golden: %v", err)
		}
		t.Log("golden rewritten — review the diff before committing")
		return
	}

	want, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read %s: %v (regenerate with -update-routes)", goldenPath, err)
	}
	if string(want) == got {
		return
	}
	wantLines, gotLines := strings.Split(string(want), "\n"), strings.Split(got, "\n")
	t.Errorf("route table changed (%d → %d routes). If intended, regenerate:\n"+
		"  go test ./internal/app/ -run TestRouteManifest -update-routes\n"+
		"and READ the diff: an operation that lost its tier is open to everyone.", len(wantLines)-1, len(gotLines)-1)
	for _, d := range diffLines(wantLines, gotLines) {
		t.Error(d)
	}
}

func diffLines(want, got []string) []string {
	var out []string
	for _, l := range want {
		if l != "" && !slices.Contains(got, l) {
			out = append(out, "  - "+l)
		}
	}
	for _, l := range got {
		if l != "" && !slices.Contains(want, l) {
			out = append(out, "  + "+l)
		}
	}
	if len(out) > 40 {
		out = append(out[:40], fmt.Sprintf("  … and %d more", len(out)-40))
	}
	return out
}

var publicWrites = map[string]string{
	"POST /api/trust/callback":      "HMAC X-Trust-Signature over the raw body",
	"POST /api/auth/oauth/callback": "the OAuth authorization code itself",
	"POST /api/auth/logout":         "destroys a session; nothing to protect",
	"POST /api/v1/topics/{topic_id}/views": "an anonymous view beacon; it moves only a counter the same reader " +
		"could move by reloading the page",
	"POST /api/v1/toolsets/{toolset_id}/resources/{resource_id}/downloads": "issues a toolset download link, which " +
		"anonymous readers have always been given; it moves only that resource's download counter",
	"POST /api/v1/galgame-resources/{resource_id}/downloads": "issues a galgame resource's links and codes, which " +
		"anonymous readers have always been given; it moves only that resource's download counter",
	"POST /api/v1/letmoe-resources/{resource_id}/downloads": "relays a www.letmoe.com resource's links, which " +
		"letmoe gives anonymous readers too; it moves only that resource's download counter on letmoe",
	"POST /api/v1/moyu-patch-resources/{resource_id}/downloads": "issues the link of a file www.moyu.moe hosts, which " +
		"moyu gives anonymous readers too; it changes nothing",
}

// A Deps.Mount route is no huma operation and so has no tier to check here.
var relays = map[string]string{
	"/api/v1/chat/{path...}": "the relay resolves the caller with httpapi.RequireIdentity before it forwards anything " +
		"(TestChatRelayRefusesAnonymousBeforeUpstream)",
	"/api/v1/agent/{path...}": "the relay resolves the caller with httpapi.RequireIdentity before it forwards anything " +
		"(TestAgentRelayRefusesAnonymousBeforeUpstream)",
}

func TestEveryWriteIsAuthenticated(t *testing.T) {
	for _, v := range unauthenticatedWrites(t, boot(t)) {
		t.Error(v)
	}
}

func TestAnOptionalV1WriteFailsTheAuthCheck(t *testing.T) {
	a := boot(t)
	huma.Register(a.APIv1, httpapi.Optional(huma.Operation{
		OperationID: "testOptionalWrite",
		Method:      http.MethodPost,
		Path:        "/_test/optional-write",
		Summary:     "Test-only optional write",
		Description: "A non-GET v1 operation that is not required.",
	}), func(context.Context, *struct{}) (*struct{}, error) {
		return nil, nil
	})
	a.routes = append(a.routes, "POST /api/v1/_test/optional-write")
	flagged := slices.ContainsFunc(unauthenticatedWrites(t, a), func(v string) bool {
		return strings.HasPrefix(v, "POST /api/v1/_test/optional-write ")
	})
	if !flagged {
		t.Fatal("an optional v1 POST passed the write-authentication check")
	}
}

func unauthenticatedWrites(t *testing.T, a *App) []string {
	t.Helper()
	var bad []string
	for _, r := range routesOf(t, a) {
		if r.method == "" || r.method == http.MethodGet || r.guard == string(httpapi.TierRequired) {
			continue
		}
		if publicWrites[r.method+" "+r.path] != "" || relays[r.path] != "" {
			continue
		}
		bad = append(bad, fmt.Sprintf("%s %s mutates without authentication (%s).\n"+
			"If that is deliberate, add it to publicWrites with the reason.", r.method, r.path, r.guard))
	}
	return bad
}

// Outside /api/v1 only these are served. A new route belongs in the document.
func TestNothingNewIsServedOutsideV1(t *testing.T) {
	want := []string{"/", "GET /healthz", "POST /api/auth/logout", "POST /api/auth/oauth/callback", "POST /api/trust/callback"}
	var got []string
	for _, pattern := range boot(t).routes {
		_, path, found := strings.Cut(pattern, " ")
		if !found {
			path = pattern
		}
		if !httpapi.IsV1Path(path) {
			got = append(got, pattern)
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("served outside v1: %q, want %q", got, want)
	}
}

func testConfig() *config.Config {
	cfg := &config.Config{}
	cfg.CORS.AllowOrigins = "https://www.kungal.com"
	cfg.Server.Mode = "prod"
	return cfg
}
