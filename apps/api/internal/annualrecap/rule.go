package annualrecap

import "sort"

// Eligible is who receives a recap, in id order. The accounts export has
// already required more than 90 days since registration and more than 100
// moemoepoint; what is left to ask is whether there is a year to look back on.
func Eligible(all Sources) []*Source {
	var out []*Source
	for _, s := range all {
		if s.hasPublished() {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UserID < out[j].UserID })
	return out
}

// hasPublished leaves out a user who only collected, checked in or reacted.
func (s *Source) hasPublished() bool {
	return s.TopicCount+s.ReplyCount+s.commentCount()+s.RatingCount+
		s.ResourceCount+s.EditCount+s.QuizCount+
		s.Moyu.ResourceCount+s.Moyu.CommentCount+
		s.Letmoe.ResourceCount+s.Letmoe.CommentCount > 0
}

func (s *Source) commentCount() int { return s.TopicCommentCount + s.WallCommentCount }
