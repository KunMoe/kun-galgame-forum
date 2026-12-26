package annualrecap

import "time"

type Persona string

const (
	PersonaUploader    Persona = "uploader"
	PersonaCritic      Persona = "critic"
	PersonaTalker      Persona = "talker"
	PersonaPlayer      Persona = "player"
	PersonaCollector   Persona = "collector"
	PersonaQuizzer     Persona = "quizzer"
	PersonaRegular     Persona = "regular"
	PersonaCheerleader Persona = "cheerleader"
	PersonaWanderer    Persona = "wanderer"
)

var Personas = []Persona{
	PersonaUploader, PersonaCritic, PersonaTalker, PersonaPlayer, PersonaCollector,
	PersonaQuizzer, PersonaRegular, PersonaCheerleader, PersonaWanderer,
}

// Snapshot is annual_recap.data. Ids are stored instead of titles and names, so
// a topic hidden after the recap was made is not quoted by it.
type Snapshot struct {
	RegisteredAt     time.Time `json:"registered_at"`
	Persona          Persona   `json:"persona"`
	HasVisitedMoyu   bool      `json:"has_visited_moyu"`
	HasVisitedLetmoe bool      `json:"has_visited_letmoe"`
	Months           [12]int   `json:"months"`

	PlayedCount    int      `json:"played_count"`
	FinishedCount  int      `json:"finished_count"`
	WishedCount    int      `json:"wished_count"`
	CollectedCount int      `json:"collected_count"`
	LikedWorkCount int      `json:"liked_work_count"`
	TopTags        []Tag    `json:"top_tags"`
	TopCompany     *Company `json:"top_company"`
	IsPlayPrivate  bool     `json:"is_play_private"`

	RatingCount        int     `json:"rating_count"`
	AverageOverall     float64 `json:"average_overall"`
	SiteAverageOverall float64 `json:"site_average_overall"`
	BestWorkID         *int    `json:"best_work_id"`
	BestWorkOverall    int     `json:"best_work_overall"`

	TopicCount     int        `json:"topic_count"`
	ReplyCount     int        `json:"reply_count"`
	CommentCount   int        `json:"comment_count"`
	HottestTopicID *int       `json:"hottest_topic_id"`
	LatestNightAt  *time.Time `json:"latest_night_at"`

	ResourceCount int `json:"resource_count"`
	DownloadCount int `json:"download_count"`
	EditCount     int `json:"edit_count"`
	QuizCount     int `json:"quiz_count"`

	ReceivedLikeCount   int `json:"received_like_count"`
	ReceivedUpvoteCount int `json:"received_upvote_count"`
	GivenReactionCount  int `json:"given_reaction_count"`
	FavoritedTopicCount int `json:"favorited_topic_count"`

	AnswerCount  int `json:"answer_count"`
	CorrectCount int `json:"correct_count"`

	CheckinCount         int `json:"checkin_count"`
	LongestCheckinStreak int `json:"longest_checkin_streak"`

	Moyu   SisterSite `json:"moyu"`
	Letmoe SisterSite `json:"letmoe"`

	GalgameIndex int              `json:"galgame_index"`
	Dimensions   []DimensionScore `json:"dimensions"`
}

func (s *Source) Snapshot() Snapshot {
	out := Snapshot{
		RegisteredAt:     s.RegisteredAt,
		Persona:          s.persona(),
		HasVisitedMoyu:   s.HasVisitedMoyu,
		HasVisitedLetmoe: s.HasVisitedLetmoe,

		PlayedCount:    s.PlayedCount,
		FinishedCount:  s.FinishedCount,
		WishedCount:    s.WishedCount,
		CollectedCount: s.CollectedCount,
		LikedWorkCount: s.LikedWorkCount,
		TopTags:        s.TopTags,
		TopCompany:     s.TopCompany,
		IsPlayPrivate:  s.IsPlayPrivate,

		RatingCount:        s.RatingCount,
		SiteAverageOverall: s.SiteAverageOverall,
		BestWorkID:         s.BestWorkID,

		TopicCount:     s.TopicCount,
		ReplyCount:     s.ReplyCount,
		CommentCount:   s.commentCount(),
		HottestTopicID: s.HottestTopicID,
		LatestNightAt:  s.LatestNightAt,

		ResourceCount: s.ResourceCount,
		DownloadCount: s.DownloadCount,
		EditCount:     s.EditCount,
		QuizCount:     s.QuizCount,

		ReceivedLikeCount:   s.ReceivedLikes,
		ReceivedUpvoteCount: s.ReceivedUpvotes,
		GivenReactionCount:  s.GivenReactions,
		FavoritedTopicCount: s.FavoritedTopics,

		AnswerCount:  s.AnswerCount,
		CorrectCount: s.CorrectCount,

		CheckinCount:         s.CheckinCount,
		LongestCheckinStreak: s.LongestCheckinStreak,

		Moyu:   s.Moyu,
		Letmoe: s.Letmoe,
	}
	out.GalgameIndex, out.Dimensions = s.index()
	if s.AverageOverall != nil {
		out.AverageOverall = *s.AverageOverall
	}
	if s.BestWorkOverall != nil {
		out.BestWorkOverall = *s.BestWorkOverall
	}
	for _, months := range []map[int]int{s.Months, s.WallMonths} {
		for m, n := range months {
			if m >= 1 && m <= 12 {
				out.Months[m-1] += n
			}
		}
	}
	return out
}

// The divisors put a typical regular of each kind near 1: the 75th percentile
// of the 2026 users who did that thing at all. The persona is public with the
// recap, so an owner who hides their play records never gets one that names them.
func (s *Source) persona() Persona {
	played, shelved := float64(s.PlayedCount), float64(s.CollectedCount+s.WishedCount)
	if s.IsPlayPrivate {
		played, shelved = 0, 0
	}
	best, score := PersonaWanderer, 0.2
	for _, c := range []struct {
		persona Persona
		score   float64
	}{
		{PersonaUploader, float64(s.ResourceCount)/6 + float64(s.EditCount)/5 + float64(s.QuizCount)/3},
		{PersonaCritic, float64(s.RatingCount) / 3},
		{PersonaTalker, float64(s.TopicCount*3+s.ReplyCount+s.commentCount()) / 6},
		{PersonaPlayer, played / 5},
		{PersonaCollector, shelved / 40},
		{PersonaQuizzer, float64(s.AnswerCount) / 10},
		{PersonaRegular, float64(s.CheckinCount) / 40},
		{PersonaCheerleader, float64(s.GivenReactions) / 10},
	} {
		if c.score > score {
			best, score = c.persona, c.score
		}
	}
	return best
}
