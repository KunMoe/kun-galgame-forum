// Package annualrecap holds one frozen year-end recap per eligible user.
package annualrecap

import (
	"encoding/json"
	"io"
	"time"
)

type Tag struct {
	Name      string `json:"name"`
	WorkCount int    `json:"work_count"`
}

type Company struct {
	CompanyID int    `json:"company_id"`
	Name      string `json:"name"`
	WorkCount int    `json:"work_count"`
}

// SisterSite is what a user did on moyu or LetMoe. Several exports each fill in
// some of it.
type SisterSite struct {
	ResourceCount int `json:"resource_count"`
	DownloadCount int `json:"download_count"`
	CommentCount  int `json:"comment_count"`
	FavoriteCount int `json:"favorite_count"`
	CheckinCount  int `json:"checkin_count"`
}

// Source is one user's rows from every export, merged. Each export names only
// its own keys, so decoding them into the same value in turn adds them up.
type Source struct {
	UserID int `json:"user_id"`

	RegisteredAt         time.Time `json:"registered_at"`
	RegisteredDayCount   int       `json:"registered_day_count"`
	Moemoepoint          int       `json:"moemoepoint"`
	IsActive             bool      `json:"is_active"`
	HasVisitedLetmoe     bool      `json:"has_visited_letmoe"`
	HasVisitedMoyu       bool      `json:"has_visited_moyu"`
	CheckinCount         int       `json:"checkin_count"`
	LongestCheckinStreak int       `json:"longest_checkin_streak"`

	PlayedCount    int      `json:"played_count"`
	FinishedCount  int      `json:"finished_count"`
	WishedCount    int      `json:"wished_count"`
	CollectedCount int      `json:"collected_count"`
	TopTags        []Tag    `json:"top_tags"`
	TopCompany     *Company `json:"top_company"`
	IsPlayPrivate  bool     `json:"is_play_private"`

	Months             map[int]int `json:"months"`
	TopicCount         int         `json:"topic_count"`
	ReplyCount         int         `json:"reply_count"`
	TopicCommentCount  int         `json:"topic_comment_count"`
	HottestTopicID     *int        `json:"hottest_topic_id"`
	LatestNightAt      *time.Time  `json:"latest_night_at"`
	ResourceCount      int         `json:"resource_count"`
	DownloadCount      int         `json:"download_count"`
	EditCount          int         `json:"edit_count"`
	QuizCount          int         `json:"quiz_count"`
	RatingCount        int         `json:"rating_count"`
	AverageOverall     *float64    `json:"average_overall"`
	SiteAverageOverall float64     `json:"site_average_overall"`
	BestWorkID         *int        `json:"best_work_id"`
	BestWorkOverall    *int        `json:"best_work_overall"`
	LikedWorkCount     int         `json:"liked_work_count"`
	FavoritedTopics    int         `json:"favorited_topic_count"`
	GivenReactions     int         `json:"given_reaction_count"`
	ReceivedLikes      int         `json:"received_like_count"`
	ReceivedUpvotes    int         `json:"received_upvote_count"`
	AnswerCount        int         `json:"answer_count"`
	CorrectCount       int         `json:"correct_count"`

	WallCommentCount int         `json:"wall_comment_count"`
	WallMonths       map[int]int `json:"wall_months"`

	Moyu   SisterSite `json:"moyu"`
	Letmoe SisterSite `json:"letmoe"`
}

// Sources is keyed by user id. The accounts export comes first: it lists every
// user who may qualify, and rows about anyone else are dropped.
type Sources map[int]*Source

func (s Sources) ReadAccounts(r io.Reader) error { return s.read(r, true) }
func (s Sources) Merge(r io.Reader) error        { return s.read(r, false) }

func (s Sources) read(r io.Reader, adds bool) error {
	return eachLine(r, func(line []byte) error {
		var key struct {
			UserID int `json:"user_id"`
		}
		if err := json.Unmarshal(line, &key); err != nil {
			return err
		}
		row, ok := s[key.UserID]
		if !ok {
			if !adds {
				return nil
			}
			row = &Source{}
			s[key.UserID] = row
		}
		return json.Unmarshal(line, row)
	})
}
