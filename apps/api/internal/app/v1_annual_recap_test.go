package app

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"kun-galgame-api/internal/infrastructure/database/testdb"
	"kun-galgame-api/internal/platform/annualrecap"
)

const (
	arTopicOpen  = 930009101
	arTopicLogin = 930009102
	arTopicNSFW  = 930009103
	arTopicGone  = 930009104
)

type recapFix struct{ *quizFix }

func newRecapFix(t *testing.T) *recapFix {
	t.Helper()
	f := &recapFix{newQuizFix(t, nil)}
	clean := func() {
		testdb.Exec(t, f.db, `DELETE FROM annual_recap WHERE user_id BETWEEN 930000001 AND 930003199`)
		testdb.Exec(t, f.db, `DELETE FROM message WHERE subject_kind = 'annual_recap'`)
		testdb.Exec(t, f.db, `DELETE FROM topic WHERE id BETWEEN 930009101 AND 930009199`)
	}
	clean()
	t.Cleanup(clean)
	at := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	for _, row := range []struct {
		id, status int
		scope      string
		nsfw       bool
	}{{arTopicOpen, 0, "public", false}, {arTopicLogin, 0, "login", false}, {arTopicNSFW, 0, "public", true}, {arTopicGone, 1, "public", false}} {
		testdb.Exec(t, f.db, `INSERT INTO topic (id, title, content, status, category, user_id, access_scope, is_nsfw, like_count, reply_count, created, updated, status_update_time)
			VALUES ($1, $2, 'x', $3, 'galgame', $4, $5, $6, 3, 2, $7, $8, $9)`,
			row.id, fmt.Sprintf("Recap %d", row.id), row.status, w3UserAlice, row.scope, row.nsfw, at, at, at)
	}
	return f
}

func (f *recapFix) save(t *testing.T, edit func(*annualrecap.Source)) {
	t.Helper()
	overall, average, topic, work := 9, 8.5, arTopicOpen, g2WorkSFW
	s := &annualrecap.Source{
		UserID: w3UserAlice, RegisteredAt: time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
		CheckinCount: 12, LongestCheckinStreak: 4, PlayedCount: 7, CollectedCount: 30,
		TopTags:     []annualrecap.Tag{{Name: "学校", WorkCount: 6}},
		RatingCount: 2, AverageOverall: &average, SiteAverageOverall: 7.44, BestWorkID: &work, BestWorkOverall: &overall,
		TopicCount: 1, HottestTopicID: &topic, Months: map[int]int{1: 5},
	}
	if edit != nil {
		edit(s)
	}
	if err := annualrecap.NewStore(f.db).Save(t.Context(), 2026, []*annualrecap.Source{s}); err != nil {
		t.Fatal(err)
	}
}

func (f *recapFix) mine(t *testing.T, session string) (*http.Response, map[string]any) {
	t.Helper()
	return f.qz(t, http.MethodGet, "/api/v1/me/annual-recaps/2026", "/me/annual-recaps/{year}", session, "", nil)
}

func (f *recapFix) publish(t *testing.T, public bool) map[string]any {
	t.Helper()
	resp, body := f.qz(t, http.MethodPatch, "/api/v1/me/annual-recaps/2026", "/me/annual-recaps/{year}", "sess-alice", "", map[string]any{"is_public": public})
	if resp.StatusCode != http.StatusOK || body["is_public"] != public {
		t.Fatalf("publish %v: %d %+v", public, resp.StatusCode, body)
	}
	return body
}

func (f *recapFix) shared(t *testing.T, userID int) (*http.Response, map[string]any) {
	t.Helper()
	return f.qz(t, http.MethodGet, fmt.Sprintf("/api/v1/annual-recaps/%d", userID), "/annual-recaps/{user_id}", "", "", nil)
}

func TestV1AnnualRecapIsTheOwnersAlone(t *testing.T) {
	f := newRecapFix(t)
	f.save(t, nil)

	resp, body := f.mine(t, "")
	wantProblem(t, resp, body, http.StatusUnauthorized, "MISSING_CREDENTIAL")
	resp, body = f.mine(t, "sess-bob")
	wantProblem(t, resp, body, http.StatusNotFound, "NOT_FOUND")
	resp, body = f.qz(t, http.MethodPatch, "/api/v1/me/annual-recaps/2026", "/me/annual-recaps/{year}", "sess-bob", "", map[string]any{"is_public": true})
	wantProblem(t, resp, body, http.StatusNotFound, "NOT_FOUND")
	resp, body = f.qz(t, http.MethodPatch, "/api/v1/me/annual-recaps/2026", "/me/annual-recaps/{year}", "sess-alice", "", map[string]any{})
	wantProblem(t, resp, body, http.StatusUnprocessableEntity, "VALIDATION_FAILED")

	resp, body = f.mine(t, "sess-alice")
	if resp.StatusCode != http.StatusOK || body["is_public"] != true {
		t.Fatalf("own recap: %d %+v", resp.StatusCode, body)
	}
	if body["joined_at"] != "2024-01-02T03:04:05Z" || body["persona"] != "player" {
		t.Errorf("joined_at %v persona %v", body["joined_at"], body["persona"])
	}
	checkin := body["checkin"].(map[string]any)
	if checkin["checkin_count"] != float64(12) || checkin["counted_from_date"] != "2026-06-05" {
		t.Errorf("checkin = %v", checkin)
	}
	if body["contribution"] != nil || body["quiz_answers"] != nil {
		t.Errorf("an empty section is not null: %v %v", body["contribution"], body["quiz_answers"])
	}

	for session, want := range map[string]int{"sess-alice": 1, "sess-bob": 0} {
		_, list := f.qz(t, http.MethodGet, "/api/v1/me/annual-recaps", "/me/annual-recaps", session, "", nil)
		if items := list["items"].([]any); len(items) != want {
			t.Errorf("%s lists %d recaps, want %d", session, len(items), want)
		}
	}
}

func TestV1AnnualRecapPublishAndWithdraw(t *testing.T) {
	f := newRecapFix(t)
	f.save(t, nil)
	missing := func(why string, userID int) {
		t.Helper()
		resp, body := f.shared(t, userID)
		if resp.StatusCode != http.StatusNotFound || body["code"] != "NOT_FOUND" {
			t.Errorf("%s: %d %+v, want NOT_FOUND", why, resp.StatusCode, body)
		}
	}
	missing("a user without a recap", w3UserBob)
	if resp, body := f.shared(t, w3UserAlice); resp.StatusCode != http.StatusOK {
		t.Fatalf("a new recap is not open: %d %+v", resp.StatusCode, body)
	}

	f.publish(t, false)
	missing("a withdrawn recap", w3UserAlice)
	f.save(t, func(s *annualrecap.Source) { s.CheckinCount = 99 })
	missing("a withdrawn recap after another import", w3UserAlice)

	f.publish(t, true)
	resp, body := f.shared(t, w3UserAlice)
	if resp.StatusCode != http.StatusOK || body["checkin"].(map[string]any)["checkin_count"] != float64(99) {
		t.Fatalf("published again: %d %+v", resp.StatusCode, body)
	}

	next := &annualrecap.Source{UserID: w3UserAlice, RegisteredAt: time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC), CheckinCount: 1}
	if err := annualrecap.NewStore(f.db).Save(t.Context(), 2027, []*annualrecap.Source{next}); err != nil {
		t.Fatal(err)
	}
	if err := annualrecap.NewStore(f.db).SetPublic(t.Context(), w3UserAlice, 2027, false); err != nil {
		t.Fatal(err)
	}
	if _, body = f.shared(t, w3UserAlice); body["year"] != float64(2026) {
		t.Errorf("year = %v, want the published one and not the newer private one", body["year"])
	}
}

func TestV1AnnualRecapStartsPrivateForASignInOnlyProfile(t *testing.T) {
	f := newRecapFix(t)
	settings := func(required bool) {
		t.Helper()
		resp, body := f.qz(t, http.MethodPut, "/api/v1/me/profile-settings", "/me/profile-settings", "sess-alice", "", map[string]any{"is_sign_in_required": required})
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("profile settings: %d %+v", resp.StatusCode, body)
		}
	}
	settings(true)
	t.Cleanup(func() { settings(false) })
	f.save(t, nil)
	resp, body := f.shared(t, w3UserAlice)
	wantProblem(t, resp, body, http.StatusNotFound, "NOT_FOUND")

	f.publish(t, true)
	if resp, body = f.shared(t, w3UserAlice); resp.StatusCode != http.StatusOK {
		t.Errorf("the owner opened it and it stayed closed: %d %+v", resp.StatusCode, body)
	}
}

func TestV1AnnualRecapListsWhatIsPublished(t *testing.T) {
	f := newRecapFix(t)
	at := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	store := annualrecap.NewStore(f.db)
	var all []*annualrecap.Source
	for _, id := range []int{w3UserAlice, w3UserBob, w3UserOther, w3UserBanned} {
		all = append(all, &annualrecap.Source{UserID: id, RegisteredAt: at, RatingCount: 1})
	}
	if err := store.Save(t.Context(), 2026, all); err != nil {
		t.Fatal(err)
	}
	if err := store.SetPublic(t.Context(), w3UserBob, 2026, false); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int{w3UserAlice, w3UserBob, w3UserBanned} {
		if err := store.MarkViewed(t.Context(), id, 2026); err != nil {
			t.Fatal(err)
		}
	}
	resp, body := f.qz(t, http.MethodGet, "/api/v1/annual-recaps?limit=50", "/annual-recaps", "", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list: %d %+v", resp.StatusCode, body)
	}
	var names []string
	for _, item := range body["items"].([]any) {
		names = append(names, item.(map[string]any)["owner"].(map[string]any)["name"].(string))
	}
	if !slices.Equal(names, []string{"alice"}) {
		t.Errorf("listed %v, want neither a withdrawn recap, nor one never opened, nor the banned owner's", names)
	}
}

func TestV1AnnualRecapPublicLeavesOut(t *testing.T) {
	f := newRecapFix(t)
	both := func(t *testing.T, edit func(*annualrecap.Source)) (own, public map[string]any) {
		t.Helper()
		f.save(t, edit)
		f.publish(t, true)
		_, public = f.shared(t, w3UserAlice)
		_, own = f.mine(t, "sess-alice")
		return own, public
	}
	best := func(b map[string]any) any { return b["ratings"].(map[string]any)["best_work"] }
	topic := func(b map[string]any) any { return b["discussion"].(map[string]any)["hottest_topic"] }

	own, public := both(t, nil)
	if best(own) == nil || best(public) == nil || topic(own) == nil || topic(public) == nil || public["games"] == nil {
		t.Fatalf("an open recap hides something\nown %+v\npublic %+v", own, public)
	}

	nsfw := g2WorkNSFW
	own, public = both(t, func(s *annualrecap.Source) { s.BestWorkID = &nsfw })
	if best(own) == nil || best(public) != nil {
		t.Errorf("NSFW best work: own %v, public %v", best(own), best(public))
	}

	own, public = both(t, func(s *annualrecap.Source) { s.IsPlayPrivate = true })
	if own["games"] == nil || own["games"].(map[string]any)["is_private"] != true || public["games"] != nil {
		t.Errorf("private play records: own %v, public %v", own["games"], public["games"])
	}

	for id, ownSees := range map[int]bool{arTopicLogin: true, arTopicNSFW: true, arTopicGone: false} {
		own, public = both(t, func(s *annualrecap.Source) { s.HottestTopicID = &id })
		if (topic(own) != nil) != ownSees || topic(public) != nil {
			t.Errorf("topic %d: own %v, public %v", id, topic(own), topic(public))
		}
	}
}

func TestV1AnnualRecapOfABannedOwnerIsGone(t *testing.T) {
	f := newRecapFix(t)
	f.save(t, func(s *annualrecap.Source) { s.UserID = w3UserBanned })
	if err := annualrecap.NewStore(f.db).SetPublic(t.Context(), w3UserBanned, 2026, true); err != nil {
		t.Fatal(err)
	}
	resp, body := f.shared(t, w3UserBanned)
	wantProblem(t, resp, body, http.StatusNotFound, "NOT_FOUND")
}

func TestAnnualRecapNoticeIsSentOnce(t *testing.T) {
	f := newRecapFix(t)
	f.save(t, nil)
	store := annualrecap.NewStore(f.db)
	for range 2 {
		if _, err := store.Notify(t.Context(), 2026); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := store.NoticeCount(t.Context(), 2026); err != nil || n != 1 {
		t.Errorf("notice count = %d, %v, want 1", n, err)
	}
	resp, body := f.qz(t, http.MethodGet, "/api/v1/me/notifications?limit=50", "/me/notifications", "sess-alice", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("notifications: %d %+v", resp.StatusCode, body)
	}
	var found int
	for _, item := range body["items"].([]any) {
		row := item.(map[string]any)
		if row["path"] == "/annual-recap/2026" && row["notification_type"] == "system_notice" {
			found++
		}
	}
	if found != 1 {
		t.Errorf("%d recap notices, want 1", found)
	}
}
