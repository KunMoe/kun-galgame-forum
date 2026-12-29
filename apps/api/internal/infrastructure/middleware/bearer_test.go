package middleware

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"kun-galgame-api/pkg/oauthclient"
	"kun-galgame-api/pkg/perm"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

const goodToken = "good-token"

type stubVerifier struct{ err error }

func (s stubVerifier) Verify(_ context.Context, raw string) (*oauthclient.AccessClaims, error) {
	if s.err != nil {
		return nil, s.err
	}
	if raw != goodToken {
		return nil, stderrors.New("bad token")
	}
	return &oauthclient.AccessClaims{
		ID:        1207,
		Name:      "kun",
		Roles:     []string{"user", "creator"},
		SiteRoles: []string{"moderator"},
		ClientID:  "kungal-app",
	}, nil
}

type seenLog struct{ calls [][]string }

type echoed struct {
	Anon     bool            `json:"anon"`
	ID       int             `json:"id"`
	Roles    []string        `json:"roles"`
	Bearer   bool            `json:"bearer"`
	Token    string          `json:"token"`
	Moderate bool            `json:"moderate"`
	Hide     bool            `json:"hide"`
	Outcome  IdentityOutcome `json:"outcome"`
}

func newAuthApp(t *testing.T, verifier AccessTokenVerifier, firstSeen FirstSeen) http.Handler {
	t.Helper()
	rdb := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})
	authn := NewAuthenticator(rdb, nil, NewBearer(verifier, rdb, firstSeen))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := authn.ResolveIdentity(w, r)
		if !id.OK() {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(echoed{Anon: true, Outcome: id.Outcome})
			return
		}
		u := id.User
		_ = json.NewEncoder(w).Encode(echoed{
			ID: u.ID, Roles: u.Roles, Bearer: u.ViaBearer(), Outcome: id.Outcome,
			Token: id.AccessToken, Moderate: u.CanModerate(), Hide: u.Can(perm.TopicHide),
		})
	})
}

func call(t *testing.T, app http.Handler, path, authorization string) (int, echoed) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	body := rec.Body.Bytes()
	var out echoed
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("%s: %s", path, body)
	}
	return rec.Code, out
}

func TestBearerAuthenticatesWithoutStaffPowers(t *testing.T) {
	var seen seenLog
	app := newAuthApp(t, stubVerifier{}, func(_ context.Context, uid int, roles []string) error {
		seen.calls = append(seen.calls, roles)
		return nil
	})

	for range 2 {
		status, got := call(t, app, "/required", "Bearer "+goodToken)
		if status != http.StatusOK || !got.Bearer || got.ID != 1207 || got.Token != goodToken {
			t.Fatalf("status %d, %+v", status, got)
		}
		if slices.Contains(got.Roles, "moderator") || !slices.Contains(got.Roles, "creator") {
			t.Errorf("roles = %v, want staff roles stripped and the rest kept", got.Roles)
		}
		if got.Moderate {
			t.Error("a Bearer user must not moderate")
		}
	}

	if len(seen.calls) != 1 {
		t.Fatalf("first-seen ran %d times, want once", len(seen.calls))
	}
	if !slices.Contains(seen.calls[0], "moderator") {
		t.Errorf("first-seen got %v; the trust boost needs the unstripped roles", seen.calls[0])
	}
}

func TestBearerNeverReachesStaffGates(t *testing.T) {
	t.Cleanup(func() { perm.SetUserOverrides(nil) })
	perm.SetUserOverrides(map[int][]perm.Override{
		1207: {{Permission: perm.TopicHide, Effect: perm.EffectGrant}},
	})
	app := newAuthApp(t, stubVerifier{}, nil)

	status, got := call(t, app, "/required", "Bearer "+goodToken)
	if status != http.StatusOK || got.Hide || got.Moderate {
		t.Errorf("a Bearer user holds a staff power through a personal grant: status %d, %+v", status, got)
	}
	if !perm.CanUser(1207, nil, perm.TopicHide) {
		t.Fatal("fixture broken: the override should grant on the web path")
	}
}

func TestBearerFailures(t *testing.T) {
	for _, tc := range []struct {
		why        string
		verifier   AccessTokenVerifier
		firstSeen  FirstSeen
		path, auth string
		want       IdentityOutcome
	}{
		{"a bad token is refused", stubVerifier{}, nil,
			"/required", "Bearer expired", IdentityBearerInvalid},
		{"an empty bearer is still a bearer", stubVerifier{}, nil,
			"/required", "Bearer ", IdentityBearerInvalid},
		{"closed channel", nil, nil,
			"/required", "Bearer " + goodToken, IdentityBearerInvalid},
		{"an unreachable OP is not a logout", stubVerifier{err: oauthclient.ErrKeysUnavailable}, nil,
			"/required", "Bearer " + goodToken, IdentityBearerKeysUnavailable},
		{"first-seen provisioning failed", stubVerifier{}, func(context.Context, int, []string) error { return stderrors.New("db down") },
			"/required", "Bearer " + goodToken, IdentityBearerProvisioningFailed},
	} {
		app := newAuthApp(t, tc.verifier, tc.firstSeen)
		if _, got := call(t, app, tc.path, tc.auth); got.Outcome != tc.want {
			t.Errorf("%s: outcome %s, want %s", tc.why, got.Outcome, tc.want)
		}
	}
}

func TestFailedFirstSeenIsRetried(t *testing.T) {
	calls := 0
	app := newAuthApp(t, stubVerifier{}, func(context.Context, int, []string) error {
		calls++
		if calls == 1 {
			return stderrors.New("db blip")
		}
		return nil
	})
	call(t, app, "/required", "Bearer "+goodToken)
	if status, _ := call(t, app, "/required", "Bearer "+goodToken); status != http.StatusOK {
		t.Fatalf("second request: status %d", status)
	}
	if calls != 2 {
		t.Errorf("first-seen ran %d times, want the failed run retried once", calls)
	}
}

func TestNonBearerAuthorizationStaysOnTheCookiePath(t *testing.T) {
	app := newAuthApp(t, stubVerifier{}, nil)
	for _, auth := range []string{"", "Basic Zm9vOmJhcg=="} {
		if _, got := call(t, app, "/required", auth); got.Outcome != IdentityAnonymous {
			t.Errorf("Authorization %q: outcome %s, want the cookie path's %s", auth, got.Outcome, IdentityAnonymous)
		}
	}
}

func TestBearerUserHasNoStaffPowers(t *testing.T) {
	u := &UserInfo{ID: 1207, Roles: []string{"user", "moderator", "admin"}, viaBearer: true}
	if u.CanModerate() || u.CanAdminister() || u.Can(perm.TopicHide) {
		t.Errorf("a Bearer UserInfo exercised a staff power: moderate=%v administer=%v hide=%v",
			u.CanModerate(), u.CanAdminister(), u.Can(perm.TopicHide))
	}
}
