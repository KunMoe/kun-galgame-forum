package app

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"kun-galgame-api/internal/infrastructure/database/testdb"
	"kun-galgame-api/internal/platform/annualrecap"
)

type grant struct {
	user, points int
	key          string
}

func (f *recapFix) useAward(award annualrecap.AwardFunc) { f.AnnualRecapAward = award }

func (f *recapFix) act(t *testing.T, method, action, session string, payload any) (*http.Response, map[string]any) {
	t.Helper()
	return f.qz(t, method, "/api/v1/me/annual-recaps/2026/"+action, "/me/annual-recaps/{year}/"+action, session, "", payload)
}

func ownerState(t *testing.T, body map[string]any) map[string]any {
	t.Helper()
	state, ok := body["owner_state"].(map[string]any)
	if !ok {
		t.Fatalf("no owner_state: %+v", body)
	}
	return state
}

func TestV1AnnualRecapDrawsOnce(t *testing.T) {
	f := newRecapFix(t)
	var grants []grant
	var fail error
	f.useAward(func(user, points int, _, _, key string) error {
		grants = append(grants, grant{user, points, key})
		return fail
	})
	f.save(t, nil)

	resp, body := f.act(t, http.MethodPost, "draw", "sess-bob", nil)
	wantProblem(t, resp, body, http.StatusNotFound, "NOT_FOUND")

	fail = errors.New("account service is down")
	resp, body = f.act(t, http.MethodPost, "draw", "sess-alice", nil)
	wantProblem(t, resp, body, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE")
	if _, own := f.mine(t, "sess-alice"); ownerState(t, own)["draw"] != nil {
		t.Errorf("a draw that was never paid is shown: %v", ownerState(t, own))
	}

	fail = nil
	resp, body = f.act(t, http.MethodPost, "draw", "sess-alice", nil)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("draw: %d %+v", resp.StatusCode, body)
	}
	if len(grants) != 2 || grants[0] != grants[1] {
		t.Fatalf("grants = %+v, want the retry to repeat the same number under the same key", grants)
	}
	if grants[1].user != w3UserAlice || body["moemoepoint_awarded"] != float64(grants[1].points) ||
		grants[1].points < annualrecap.MinDraw || grants[1].points > annualrecap.MaxDraw {
		t.Errorf("grant %+v, answer %v", grants[1], body["moemoepoint_awarded"])
	}

	resp, body = f.act(t, http.MethodPost, "draw", "sess-alice", nil)
	wantProblem(t, resp, body, http.StatusConflict, "ALREADY_EXISTS")
	f.save(t, nil)
	resp, body = f.act(t, http.MethodPost, "draw", "sess-alice", nil)
	wantProblem(t, resp, body, http.StatusConflict, "ALREADY_EXISTS")
	if len(grants) != 2 {
		t.Errorf("%d grants, want 2", len(grants))
	}
}

func TestV1AnnualRecapIsAnnouncedUntilOpened(t *testing.T) {
	f := newRecapFix(t)
	unviewed := func() any {
		t.Helper()
		resp, body := f.qz(t, http.MethodGet, "/api/v1/me", "/me", "sess-alice", "", nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("me: %d %+v", resp.StatusCode, body)
		}
		return body["unviewed_annual_recap_year"]
	}
	if got := unviewed(); got != nil {
		t.Errorf("without a recap: %v, want null", got)
	}
	f.save(t, nil)
	f.mine(t, "sess-alice")
	if got := unviewed(); got != float64(2026) {
		t.Errorf("reading alone counted as opening: %v, want 2026", got)
	}
	resp, body := f.act(t, http.MethodPut, "view", "sess-alice", nil)
	if resp.StatusCode != http.StatusOK || ownerState(t, body)["is_viewed"] != true {
		t.Fatalf("view: %d %+v", resp.StatusCode, body)
	}
	f.save(t, nil)
	if got := unviewed(); got != nil {
		t.Errorf("after opening and another import: %v, want null", got)
	}
	resp, body = f.act(t, http.MethodPut, "view", "sess-bob", nil)
	wantProblem(t, resp, body, http.StatusNotFound, "NOT_FOUND")
}

func TestV1AnnualRecapFeedback(t *testing.T) {
	f := newRecapFix(t)
	f.save(t, nil)
	put := func(text any) map[string]any {
		t.Helper()
		resp, body := f.act(t, http.MethodPut, "feedback", "sess-alice", map[string]any{"recap_feedback": text})
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("feedback: %d %+v", resp.StatusCode, body)
		}
		return ownerState(t, body)
	}
	list := func(session string) (*http.Response, map[string]any) {
		return f.qz(t, http.MethodGet, "/api/v1/admin/annual-recaps/2026/feedback", "/admin/annual-recaps/{year}/feedback", session, "", nil)
	}
	f.putSession(t, "sess-admin", w3UserStaff, "admin")

	if got := put("  第一版  ")["recap_feedback"]; got != "第一版" {
		t.Errorf("stored %q, want it trimmed", got)
	}
	put("第二版")
	resp, body := list("sess-admin")
	items, _ := body["items"].([]any)
	if resp.StatusCode != http.StatusOK || len(items) != 1 || items[0].(map[string]any)["recap_feedback"] != "第二版" {
		t.Fatalf("staff read %d %+v, want only the latest text", resp.StatusCode, body)
	}
	resp, body = list("sess-alice")
	wantProblem(t, resp, body, http.StatusForbidden, "PERMISSION_REQUIRED")

	f.publish(t, true)
	_, public := f.shared(t, w3UserAlice)
	if public["owner_state"] != nil {
		t.Errorf("the public recap carries the owner's state: %v", public["owner_state"])
	}

	if got := put(nil)["recap_feedback"]; got != nil {
		t.Errorf("null left %v behind", got)
	}
	if _, body = list("sess-admin"); body["total"] != float64(0) {
		t.Errorf("withdrawn feedback is still listed: %+v", body)
	}
	resp, body = f.act(t, http.MethodPut, "feedback", "sess-alice", map[string]any{"recap_feedback": strings.Repeat("长", 2001)})
	wantProblem(t, resp, body, http.StatusUnprocessableEntity, "VALIDATION_FAILED")

	resp, body = f.qz(t, http.MethodGet, "/api/v1/admin/annual-recaps/2026", "/admin/annual-recaps/{year}", "sess-admin", "", nil)
	if resp.StatusCode != http.StatusOK || body["recap_count"] != float64(1) || body["public_count"] != float64(1) || body["recap_feedback_count"] != float64(0) {
		t.Errorf("usage: %d %+v", resp.StatusCode, body)
	}
	resp, body = f.qz(t, http.MethodGet, "/api/v1/admin/annual-recaps/2026", "/admin/annual-recaps/{year}", "sess-bob", "", nil)
	wantProblem(t, resp, body, http.StatusForbidden, "PERMISSION_REQUIRED")
}

func TestV1AnnualRecapRanking(t *testing.T) {
	f := newRecapFix(t)
	at := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	var all []*annualrecap.Source
	for id, ratings := range map[int]int{w3UserAlice: 5, w3UserBob: 20, w3UserOther: 5, w3UserBanned: 50, w3UserGrant: 1} {
		all = append(all, &annualrecap.Source{UserID: id, RegisteredAt: at, RatingCount: ratings})
	}
	if err := annualrecap.NewStore(f.db).Save(t.Context(), 2026, all); err != nil {
		t.Fatal(err)
	}
	const path, spec = "/api/v1/annual-recap-rankings/2026", "/annual-recap-rankings/{year}"
	resp, body := f.qz(t, http.MethodGet, path, spec, "", "", nil)
	wantProblem(t, resp, body, http.StatusUnauthorized, "MISSING_CREDENTIAL")

	var names []string
	var ranks []float64
	for _, page := range []string{"1", "2", "3"} {
		resp, body = f.qz(t, http.MethodGet, path+"?limit=2&page="+page, spec, "sess-alice", "", nil)
		if resp.StatusCode != http.StatusOK || body["total"] != float64(5) {
			t.Fatalf("page %s: %d %+v", page, resp.StatusCode, body)
		}
		for _, item := range body["items"].([]any) {
			row := item.(map[string]any)
			names = append(names, row["owner"].(map[string]any)["name"].(string))
			ranks = append(ranks, row["ranking"].(float64))
		}
	}
	if strings.Join(names, ",") != "bob,alice,other,grantee" {
		t.Errorf("order = %v, want the banned leader left out and equal scores by user id", names)
	}
	if len(ranks) != 4 || ranks[0] != 2 || ranks[1] != 3 || ranks[2] != 3 || ranks[3] != 5 {
		t.Errorf("ranks = %v, want 2 3 3 5", ranks)
	}
	_, own := f.mine(t, "sess-other")
	index := own["galgame_index"].(map[string]any)
	if index["ranking"] != float64(3) || index["recap_count"] != float64(5) {
		t.Errorf("own place = %v, want 3 of 5 as in the ranking", index)
	}
}

func TestV1AnnualRecapCarriesTheSiteReport(t *testing.T) {
	f := newRecapFix(t)
	f.save(t, nil)
	if _, own := f.mine(t, "sess-alice"); own["site_report"] != nil {
		t.Errorf("a report nobody made: %v", own["site_report"])
	}
	last := [12]int{10}
	site := annualrecap.Site{
		Growth:          []annualrecap.Growth{{Metric: "rating", ThisYear: [12]int{1}, Total: 1}, {Metric: "user", ThisYear: [12]int{5, 7}, LastYear: &last, Total: 30}},
		RepositoryCount: 42, StarCount: 9, CommitCount: 8, Repositories: []annualrecap.Repository{{Owner: "KunMoe", Name: "kun-galgame-forum", StarCount: 9, CommitCount: 8}},
	}
	t.Cleanup(func() { testdb.Exec(t, f.db, `DELETE FROM annual_recap_site WHERE year = 2026`) })
	if err := annualrecap.NewStore(f.db).SaveSite(t.Context(), 2026, site); err != nil {
		t.Fatal(err)
	}
	f.publish(t, true)
	_, public := f.shared(t, w3UserAlice)
	report := public["site_report"].(map[string]any)
	if counted, err := time.Parse(time.RFC3339, report["counted_at"].(string)); err != nil || time.Since(counted) > time.Hour {
		t.Errorf("counted_at = %v, want when the report was saved", report["counted_at"])
	}
	growth := report["growth"].([]any)
	first, second := growth[0].(map[string]any), growth[1].(map[string]any)
	if first["metric"] != "user" || first["new_count"] != float64(12) || first["last_year_count"] != float64(10) || first["all_time_count"] != float64(30) {
		t.Errorf("first growth = %v, want user in its fixed place", first)
	}
	if second["metric"] != "rating" || second["last_year_count"] != nil {
		t.Errorf("second growth = %v", second)
	}
	if open := report["open_source"].(map[string]any); open["repository_count"] != float64(42) || len(open["repositories"].([]any)) != 1 {
		t.Errorf("open source = %v", open)
	}
}
