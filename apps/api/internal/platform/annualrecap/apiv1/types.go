package apiv1

import (
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/annualrecap"

	"github.com/danielgtaylor/huma/v2"
)

type Persona string

func (Persona) Schema(huma.Registry) *huma.Schema {
	values := make([]string, len(annualrecap.Personas))
	for i, p := range annualrecap.Personas {
		values[i] = string(p)
	}
	return repr.ClosedEnum(values...)
}

type Dimension string

func (Dimension) Schema(huma.Registry) *huma.Schema {
	values := make([]string, len(annualrecap.Dimensions))
	for i, d := range annualrecap.Dimensions {
		values[i] = string(d)
	}
	return repr.ClosedEnum(values...)
}

type AnnualRecapEntry struct {
	Object   string `json:"object" enum:"annual_recap_entry" maxLength:"18" doc:"Type discriminant. Always annual_recap_entry."`
	Year     int    `json:"year" minimum:"1970" maximum:"9999" doc:"The calendar year the recap covers."`
	IsPublic bool   `json:"is_public" doc:"Whether the caller has published it."`
	IsViewed bool   `json:"is_viewed" doc:"Whether the caller has opened it."`
}

type AnnualRecapSummary struct {
	Object    string        `json:"object" enum:"annual_recap_summary" maxLength:"20" doc:"Type discriminant. Always annual_recap_summary."`
	Year      int           `json:"year" minimum:"1970" maximum:"9999" doc:"The calendar year the recap covers."`
	Owner     repr.UserRef  `json:"owner" doc:"Whose year it is."`
	Persona   Persona       `json:"persona" doc:"What the owner did most of this year."`
	UpdatedAt repr.DateTime `json:"updated_at" doc:"When the recap was published or its numbers last changed."`
}

type AnnualRecap struct {
	Object   string        `json:"object" enum:"annual_recap" maxLength:"12" doc:"Type discriminant. Always annual_recap."`
	Year     int           `json:"year" minimum:"1970" maximum:"9999" doc:"The calendar year the recap covers, in Asia/Shanghai."`
	Owner    repr.UserRef  `json:"owner" doc:"Whose year it is."`
	JoinedAt repr.DateTime `json:"joined_at" doc:"When the owner's account was created."`
	Persona  Persona       `json:"persona" doc:"What the owner did most of this year, relative to how much of it a typical user does. wanderer when nothing stands out."`
	IsPublic bool          `json:"is_public" doc:"Whether anyone may read this recap through getAnnualRecap. true until the owner withdraws it; false at first for an owner whose profile is shown to signed-in users only."`

	Sites               AnnualRecapSites         `json:"sites" doc:"Which sister sites the owner signed in to this year."`
	MonthlyActionCounts []int                    `json:"monthly_action_counts" minItems:"12" maxItems:"12" minimum:"0" doc:"What the owner posted, rated, uploaded, edited, answered or reacted to on this forum, per month, January first."`
	Games               *AnnualRecapGames        `json:"games" doc:"Works the owner marked, collected or liked. null when there were none, and in the public recap of an owner who keeps their play records private."`
	Ratings             *AnnualRecapRatings      `json:"ratings" doc:"Ratings the owner published. null when there were none."`
	Discussion          AnnualRecapDiscussion    `json:"discussion" doc:"What the owner wrote. All zero for an owner who only read."`
	Contribution        *AnnualRecapContribution `json:"contribution" doc:"What the owner added for others. null when there was nothing."`
	Response            *AnnualRecapResponse     `json:"response" doc:"Reactions the owner received and gave. null when there were none."`
	QuizAnswers         *AnnualRecapQuiz         `json:"quiz_answers" doc:"Quiz answers. null when there were none."`
	Checkin             *AnnualRecapCheckin      `json:"checkin" doc:"Daily check-ins. null when there were none."`
	Moyu                *AnnualRecapSisterSite   `json:"moyu" doc:"What the owner did on moyu.moe. null when there was nothing."`
	Letmoe              *AnnualRecapSisterSite   `json:"letmoe" doc:"What the owner did on letmoe.com. null when there was nothing."`
	GalgameIndex        AnnualRecapIndex         `json:"galgame_index" doc:"The year in one number, and the owner's place in the ranking."`

	SiteReport *AnnualSiteReport      `json:"site_report" doc:"How the site itself did that year; the same in every recap. null when it was not made."`
	OwnerState *AnnualRecapOwnerState `json:"owner_state" doc:"What the owner did with the recap. null in the public recap."`
}

type AnnualRecapSites struct {
	HasVisitedMoyu   bool `json:"has_visited_moyu" doc:"Whether the owner signed in to moyu.moe this year."`
	HasVisitedLetmoe bool `json:"has_visited_letmoe" doc:"Whether the owner signed in to letmoe.com this year."`
}

type AnnualRecapGames struct {
	IsPrivate      bool                `json:"is_private" doc:"Whether the owner keeps their play records private, so the public recap leaves games out."`
	PlayedCount    int                 `json:"played_count" minimum:"0" doc:"Works marked as playing, finished, on hold or dropped, rated, or given a playtime this year. When a work was played is not recorded, only when it was marked."`
	FinishedCount  int                 `json:"finished_count" minimum:"0" doc:"Works marked as finished this year."`
	WishedCount    int                 `json:"wished_count" minimum:"0" doc:"Works marked as wanted this year."`
	CollectedCount int                 `json:"collected_count" minimum:"0" doc:"Works added to the owner's own collections this year. Collections copied from someone else are left out."`
	LikedWorkCount int                 `json:"liked_work_count" minimum:"0" doc:"Works liked this year."`
	FavoriteTags   []AnnualRecapTag    `json:"favorite_tags" maxItems:"5" doc:"Genres and settings that stand out among the works played or collected, against how common each is overall. Never adult tags."`
	FavoriteMaker  *AnnualRecapCompany `json:"favorite_maker" doc:"The maker of the most works played or collected. null when no maker has two."`
}

type AnnualRecapTag struct {
	TagName   string `json:"tag_name" maxLength:"100" doc:"Tag name in Chinese. Free text; never use it as a decision input."`
	WorkCount int    `json:"work_count" minimum:"0" doc:"How many of the works carry it."`
}

type AnnualRecapCompany struct {
	CompanyID   repr.DecimalID `json:"company_id" doc:"Company id."`
	CompanyName string         `json:"company_name" maxLength:"300" doc:"Company name as of the recap. Free text; never use it as a decision input."`
	WorkCount   int            `json:"work_count" minimum:"0" doc:"How many of the works it made."`
}

type AnnualRecapRatings struct {
	RatingCount        int           `json:"rating_count" minimum:"0" doc:"Ratings published this year."`
	AverageOverall     float64       `json:"average_overall" minimum:"0" maximum:"10" doc:"Their mean overall score."`
	SiteAverageOverall float64       `json:"site_average_overall" minimum:"0" maximum:"10" doc:"The mean overall score of every rating this forum shows from the same year."`
	BestWork           *repr.WorkRef `json:"best_work" doc:"The work the owner scored highest, the latest one on a tie. null when it is gone, and in the public recap when it is NSFW."`
	BestWorkOverall    int           `json:"best_work_overall" minimum:"0" maximum:"10" doc:"The score of the highest rating."`
}

type AnnualRecapDiscussion struct {
	TopicCount    int               `json:"topic_count" minimum:"0" doc:"Topics posted."`
	ReplyCount    int               `json:"reply_count" minimum:"0" doc:"Topic replies posted."`
	CommentCount  int               `json:"comment_count" minimum:"0" doc:"Comments posted, on topics and on works, ratings and resources."`
	HottestTopic  *AnnualRecapTopic `json:"hottest_topic" doc:"The owner's topic with the most likes, favorites and replies. null when there is none or it is hidden, and in the public recap when it is NSFW or not open to everyone."`
	LatestNightAt *repr.DateTime    `json:"latest_night_at" doc:"The post written deepest into a night, between 00:00 and 06:00 in Asia/Shanghai. null when there was none."`
}

type AnnualRecapTopic struct {
	TopicID    repr.DecimalID `json:"topic_id" doc:"Topic id."`
	Title      string         `json:"title" maxLength:"233" doc:"Topic title as of this read. Free text; never use it as a decision input."`
	LikeCount  int            `json:"like_count" minimum:"0" doc:"Likes as of this read."`
	ReplyCount int            `json:"reply_count" minimum:"0" doc:"Replies as of this read."`
}

type AnnualRecapContribution struct {
	ResourceCount int `json:"resource_count" minimum:"0" doc:"Galgame resources published, those that later moved to LetMoe included."`
	DownloadCount int `json:"download_count" minimum:"0" doc:"Downloads of those resources on this forum."`
	EditCount     int `json:"edit_count" minimum:"0" doc:"Edits to works."`
	QuizCount     int `json:"quiz_count" minimum:"0" doc:"Quizzes made."`
}

type AnnualRecapResponse struct {
	ReceivedLikeCount   int `json:"received_like_count" minimum:"0" doc:"Likes and other reactions the owner's posts, resources and ratings received from others."`
	ReceivedUpvoteCount int `json:"received_upvote_count" minimum:"0" doc:"Upvotes the owner's topics received from others."`
	GivenReactionCount  int `json:"given_reaction_count" minimum:"0" doc:"Reactions, likes and upvotes the owner gave."`
	FavoritedTopicCount int `json:"favorited_topic_count" minimum:"0" doc:"Topics the owner saved."`
}

type AnnualRecapQuiz struct {
	AnswerCount  int `json:"answer_count" minimum:"0" doc:"Quizzes answered."`
	CorrectCount int `json:"correct_count" minimum:"0" doc:"Answers that were right."`
}

type AnnualRecapCheckin struct {
	CheckinCount    int               `json:"checkin_count" minimum:"0" doc:"Days checked in on this forum since counted_from_date."`
	LongestRunCount int               `json:"longest_run_count" minimum:"0" doc:"The most days checked in one after another."`
	CountedFromDate repr.CalendarDate `json:"counted_from_date" doc:"The first day check-ins were recorded, or 1 January when that is later."`
}
