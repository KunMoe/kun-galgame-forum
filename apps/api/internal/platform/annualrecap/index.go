package annualrecap

import "math"

// MaxIndex is a perfect score. 10/07 is the site's own number.
const MaxIndex = 1007

type Dimension string

const (
	DimensionPlay       Dimension = "play"
	DimensionShelf      Dimension = "shelf"
	DimensionTaste      Dimension = "taste"
	DimensionTalk       Dimension = "talk"
	DimensionContribute Dimension = "contribute"
	DimensionBond       Dimension = "bond"
)

var Dimensions = []Dimension{
	DimensionPlay, DimensionShelf, DimensionTaste, DimensionTalk, DimensionContribute, DimensionBond,
}

type DimensionScore struct {
	Dimension Dimension `json:"dimension"`
	Score     int       `json:"score"`
}

// index scores each dimension on a logarithm of what the user did, out of 100
// at full, and weighs them into MaxIndex. On a plain count one user who uploaded
// 20,000 resources would leave everyone else at zero.
//
// An owner who hides their play records gets no play or shelf score: the index
// is ranked in public, and a score there would say how much they play.
func (s *Source) index() (int, []DimensionScore) {
	comments := s.commentCount() + s.Moyu.CommentCount + s.Letmoe.CommentCount
	parts := []struct {
		dimension Dimension
		amount    float64
		full      float64
		weight    float64
		isGames   bool
	}{
		{DimensionPlay, float64(s.PlayedCount) + float64(s.FinishedCount)/2, 150, 0.25, true},
		{DimensionShelf, float64(s.CollectedCount+s.WishedCount) + float64(s.LikedWorkCount)/2, 600, 0.10, true},
		{DimensionTaste, float64(s.RatingCount) + float64(s.CorrectCount)/10, 60, 0.20, false},
		{DimensionTalk, float64(s.TopicCount*3 + s.ReplyCount + comments), 300, 0.15, false},
		{DimensionContribute, float64(s.ResourceCount + s.EditCount + s.QuizCount*2 + s.Moyu.ResourceCount*2 + s.Letmoe.ResourceCount), 500, 0.20, false},
		{DimensionBond, float64(s.RegisteredDayCount/30 + s.CheckinCount + s.Moyu.CheckinCount/2 + s.ReceivedLikes + s.ReceivedUpvotes*3 + s.GivenReactions/2), 400, 0.10, false},
	}
	total := 0.0
	scores := make([]DimensionScore, 0, len(parts))
	for _, p := range parts {
		share := math.Min(1, math.Log1p(p.amount)/math.Log1p(p.full))
		if p.isGames && s.IsPlayPrivate {
			share = 0
		}
		total += share * p.weight
		scores = append(scores, DimensionScore{Dimension: p.dimension, Score: int(math.Round(share * 100))})
	}
	return int(math.Round(total * MaxIndex)), scores
}
