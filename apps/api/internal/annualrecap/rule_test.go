package annualrecap

import (
	"slices"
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
		`{"user_id":1,"has_visited_letmoe":false,"checkin_count":3}`,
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

func TestEligibleHasAYearToLookBackOn(t *testing.T) {
	all := sources(t, `
{"user_id":9,"checkin_count":9}
{"user_id":8,"checkin_count":10}
{"user_id":3}
{"user_id":2}
{"user_id":1}
{"user_id":4}
{"user_id":5}
{"user_id":6}
{"user_id":7}`,
		`{"user_id":9,"given_reaction_count":80,"liked_work_count":12}
{"user_id":3,"reply_count":1}
{"user_id":2,"rating_count":1}`,
		`{"user_id":6,"collected_count":3,"wished_count":2}
{"user_id":7,"collected_count":3,"wished_count":1}`,
		`{"user_id":1,"moyu":{"resource_count":1}}
{"user_id":5,"moyu":{"favorite_count":9}}`,
		`{"user_id":4,"wall_comment_count":1}`)
	if got := ids(Eligible(all)); !slices.Equal(got, []int{1, 2, 3, 4, 6, 8}) {
		t.Errorf("eligible = %v, want [1 2 3 4 6 8]: published anything, checked in ten days, or kept five works", got)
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

func TestPersonaNeedsMoreThanStandingOut(t *testing.T) {
	quiet := Source{ReplyCount: 3, RatingCount: 1, CheckinCount: 9}
	if p := quiet.persona(); p != PersonaWanderer {
		t.Errorf("persona = %s, want wanderer: three replies are not somebody who never stops talking", p)
	}
	quiet.CheckinCount = 10
	if p := quiet.persona(); p != PersonaRegular {
		t.Errorf("persona = %s, want the next thing that was enough", p)
	}
	quiet.ReplyCount = 10
	if p := quiet.persona(); p != PersonaTalker {
		t.Errorf("persona = %s, want talker at ten posts", p)
	}
}
