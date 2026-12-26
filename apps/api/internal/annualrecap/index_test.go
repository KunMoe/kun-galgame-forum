package annualrecap

import (
	"math"
	"math/rand/v2"
	"strings"
	"testing"
)

func TestIndexStaysInsideItsScale(t *testing.T) {
	if n, _ := (&Source{}).index(); n != 0 {
		t.Errorf("an empty year scores %d, want 0", n)
	}
	everything := Source{
		PlayedCount: 9999, FinishedCount: 9999, CollectedCount: 99999, RatingCount: 9999,
		ReplyCount: 9999, ResourceCount: 99999, CheckinCount: 365, ReceivedLikes: 9999,
	}
	n, scores := everything.index()
	if n != MaxIndex {
		t.Errorf("a year past every ceiling scores %d, want %d", n, MaxIndex)
	}
	for i, s := range scores {
		if s.Dimension != Dimensions[i] || s.Score != 100 {
			t.Errorf("dimension %d = %+v, want %s at 100", i, s, Dimensions[i])
		}
	}
}

func TestIndexHidesPrivatePlay(t *testing.T) {
	s := Source{PlayedCount: 40, CollectedCount: 300, RatingCount: 10}
	open, _ := s.index()
	s.IsPlayPrivate = true
	hidden, scores := s.index()
	if scores[0].Score != 0 || scores[1].Score != 0 || scores[2].Score == 0 {
		t.Errorf("scores = %+v, want play and shelf at 0 and taste kept", scores)
	}
	if hidden >= open {
		t.Errorf("hidden index %d is not below the open one %d", hidden, open)
	}
	s.PlayedCount, s.CollectedCount = 4000, 0
	if again, _ := s.index(); again != hidden {
		t.Errorf("a private index moved from %d to %d with what was played", hidden, again)
	}
}

func TestDrawIsAFoldedNormalInsideItsRange(t *testing.T) {
	r := rand.New(rand.NewPCG(10, 7))
	const n = 200_000
	sum, small, above := 0, 0, 0
	for range n {
		p := drawPoints(r.NormFloat64)
		if p < MinDraw || p > MaxDraw {
			t.Fatalf("drew %d, outside %d–%d", p, MinDraw, MaxDraw)
		}
		sum += p
		if float64(p-MinDraw) <= drawSpread {
			small++
		}
		if p > 300 {
			above++
		}
	}
	if mean := float64(sum) / n; math.Abs(mean-146) > 1 {
		t.Errorf("mean draw %.1f, want about 146", mean)
	}
	if share := float64(small) / n; math.Abs(share-0.683) > 0.01 {
		t.Errorf("%.3f of draws fall within one deviation of the smallest, want 0.683", share)
	}
	if share := float64(above) / n; share >= 0.05 || share < 0.02 {
		t.Errorf("%.3f of draws pass 300, want fewer than 0.05 and still some", share)
	}

	beyond := []float64{8.1, -9, 0}
	if p := drawPoints(func() float64 { v := beyond[0]; beyond = beyond[1:]; return v }); p != MinDraw {
		t.Errorf("draws beyond the top gave %d, want them drawn again down to %d", p, MinDraw)
	}
}

func TestSiteAddsUpAMetricReadTwice(t *testing.T) {
	var s Site
	for _, in := range []string{
		`{"metric":"comment","this_year":[1,0,0,0,0,0,0,0,0,0,0,2],"last_year":[1,0,0,0,0,0,0,0,0,0,0,0],"total":10}`,
		`{"metric":"comment","this_year":[3,0,0,0,0,0,0,0,0,0,0,0],"last_year":[4,0,0,0,0,0,0,0,0,0,0,0],"total":5}` + "\n" +
			`{"metric":"rating","this_year":[7,0,0,0,0,0,0,0,0,0,0,0],"last_year":null,"total":9}`,
	} {
		if err := s.ReadGrowth(strings.NewReader(in)); err != nil {
			t.Fatal(err)
		}
	}
	if len(s.Growth) != 2 || s.Growth[0].ThisYear[0] != 4 || s.Growth[0].ThisYear[11] != 2 || s.Growth[0].LastYear[0] != 5 || s.Growth[0].Total != 15 {
		t.Errorf("growth = %+v", s.Growth)
	}
	if s.Growth[1].LastYear != nil {
		t.Error("a metric without a last year got one")
	}
}

func TestRepositoriesAreRankedByStarsPlusCommits(t *testing.T) {
	var s Site
	var in strings.Builder
	in.WriteString(`{"owner":"a","name":"starred","star_count":50,"commit_count":0}` + "\n")
	in.WriteString(`{"owner":"a","name":"busy","star_count":1,"commit_count":60}` + "\n")
	for range 12 {
		in.WriteString(`{"owner":"a","name":"small","star_count":1,"commit_count":1}` + "\n")
	}
	if err := s.ReadRepositories(strings.NewReader(in.String())); err != nil {
		t.Fatal(err)
	}
	if s.RepositoryCount != 14 || s.StarCount != 63 || s.CommitCount != 72 {
		t.Errorf("totals = %d repositories, %d stars, %d commits; every repository counts", s.RepositoryCount, s.StarCount, s.CommitCount)
	}
	if len(s.Repositories) != 10 || s.Repositories[0].Name != "busy" || s.Repositories[1].Name != "starred" {
		t.Errorf("shown = %+v", s.Repositories)
	}
}
