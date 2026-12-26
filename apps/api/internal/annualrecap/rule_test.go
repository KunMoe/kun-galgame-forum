package annualrecap

import (
	"strings"
	"testing"
)

func sources(t *testing.T, accounts string, rest ...string) Sources {
	t.Helper()
	all := Sources{}
	if err := all.ReadAccounts(strings.NewReader(accounts)); err != nil {
		t.Fatal(err)
	}
	for _, r := range rest {
		if err := all.Merge(strings.NewReader(r)); err != nil {
			t.Fatal(err)
		}
	}
	return all
}

func ids(users []*Source) []int {
	out := make([]int, len(users))
	for i, u := range users {
		out[i] = u.UserID
	}
	return out
}

func TestMergeAddsEachExportAndDropsStrangers(t *testing.T) {
	all := sources(t,
		`{"user_id":1,"moemoepoint":20,"is_active":true,"checkin_count":3}`,
		"{\"user_id\":1,\"reply_count\":4,\"topic_comment_count\":2,\"months\":{\"6\":5}}\n{\"user_id\":9,\"reply_count\":8}",
		`{"user_id":1,"wall_comment_count":3,"wall_months":{"6":1,"12":2}}`,
		`{"user_id":1,"has_visited_moyu":true}`,
	)
	if len(all) != 1 {
		t.Fatalf("a user the accounts export does not list was kept: %v", all)
	}
	snap := all[1].Snapshot()
	if snap.ReplyCount != 4 || snap.CommentCount != 5 || snap.CheckinCount != 3 || !snap.HasVisitedMoyu || snap.HasVisitedLetmoe {
		t.Errorf("merged snapshot = %+v", snap)
	}
	if snap.Months[5] != 6 || snap.Months[11] != 2 {
		t.Errorf("months = %v, want 6 in June and 2 in December", snap.Months)
	}
}

func TestEligibleIsActiveOrRich(t *testing.T) {
	all := sources(t, `
{"user_id":1,"moemoepoint":7,"is_active":true,"checkin_count":10}
{"user_id":2,"moemoepoint":1001,"is_active":false,"checkin_count":10}
{"user_id":3,"moemoepoint":1000,"is_active":false,"checkin_count":10}
{"user_id":4,"moemoepoint":5000,"is_active":true,"checkin_count":9}`)

	rule := Rule{MinPoints: 1000, FallbackPoints: 500, MinUsers: 2, MinAreas: 1}
	got, points := rule.Eligible(all)
	if points != 1000 || len(got) != 2 || ids(got)[0] != 1 || ids(got)[1] != 2 {
		t.Errorf("eligible = %v at %d, want [1 2] at 1000", ids(got), points)
	}

	rule.MinUsers = 3
	got, points = rule.Eligible(all)
	if points != 500 || len(got) != 3 {
		t.Errorf("eligible = %v at %d, want three users at the fallback 500", ids(got), points)
	}
}

func TestARatingIsNotAlsoAGame(t *testing.T) {
	s := Source{RatingCount: 6, PlayedCount: 6}
	if n := s.Areas(); n != 1 {
		t.Errorf("six rated works count as %d areas, want 1", n)
	}
	s.PlayedCount = 11
	if n := s.Areas(); n != 2 {
		t.Errorf("five more played works count as %d areas, want 2", n)
	}
}

func TestPersonaOfAPrivatePlayerNamesNoGames(t *testing.T) {
	s := Source{CollectedCount: 900, PlayedCount: 80, CheckinCount: 20}
	if p := s.persona(); p != PersonaCollector {
		t.Fatalf("persona = %s, want collector", p)
	}
	s.IsPlayPrivate = true
	if p := s.persona(); p != PersonaRegular {
		t.Errorf("persona = %s, want regular", p)
	}
	if p := (&Source{CollectedCount: 5}).persona(); p != PersonaWanderer {
		t.Errorf("persona = %s, want wanderer when nothing stands out", p)
	}
}
