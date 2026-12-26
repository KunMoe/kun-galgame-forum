package annualrecap

import "sort"

// Rule is who receives a recap. The accounts export has already required a full
// year since registration; a user then needs either a visit in the last week or
// more than MinPoints moemoepoint. When that leaves fewer than MinUsers people,
// FallbackPoints replaces MinPoints.
type Rule struct {
	MinPoints      int
	FallbackPoints int
	MinUsers       int
	MinAreas       int
}

var DefaultRule = Rule{MinPoints: 1000, FallbackPoints: 500, MinUsers: 1000, MinAreas: 1}

// Eligible returns the users in id order and the moemoepoint threshold used.
func (r Rule) Eligible(all Sources) ([]*Source, int) {
	points := r.MinPoints
	picked := r.pick(all, points)
	if len(picked) < r.MinUsers {
		points = r.FallbackPoints
		picked = r.pick(all, points)
	}
	sort.Slice(picked, func(i, j int) bool { return picked[i].UserID < picked[j].UserID })
	return picked, points
}

func (r Rule) pick(all Sources, points int) []*Source {
	var out []*Source
	for _, s := range all {
		if (s.IsActive || s.Moemoepoint > points) && s.Areas() >= r.MinAreas {
			out = append(out, s)
		}
	}
	return out
}

// Areas counts the independent things a user did enough of to write about. A
// rating marks the work as finished too, so played works count under games once
// and ratings on their own.
func (s *Source) Areas() int {
	n := 0
	for _, has := range []bool{
		s.CollectedCount+s.WishedCount+max(0, s.PlayedCount-s.RatingCount) >= 5,
		s.RatingCount >= 1,
		s.TopicCount+s.ReplyCount+s.commentCount() >= 3,
		s.ResourceCount+s.EditCount+s.QuizCount >= 1,
		s.ReceivedLikes+s.ReceivedUpvotes >= 3,
		s.AnswerCount >= 5,
		s.CheckinCount >= 10,
		s.GivenReactions+s.FavoritedTopics >= 5,
	} {
		if has {
			n++
		}
	}
	return n
}

func (s *Source) commentCount() int { return s.TopicCommentCount + s.WallCommentCount }
