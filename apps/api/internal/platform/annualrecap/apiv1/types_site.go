package apiv1

import (
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/annualrecap"

	"github.com/danielgtaylor/huma/v2"
)

type AnnualRecapSisterSite struct {
	ResourceCount int `json:"resource_count" minimum:"0" doc:"Patches or resources published there. A resource that moved to LetMoe from this forum is counted here on the forum only."`
	DownloadCount int `json:"download_count" minimum:"0" doc:"Downloads of those."`
	CommentCount  int `json:"comment_count" minimum:"0" doc:"Comments posted there."`
	FavoriteCount int `json:"favorite_count" minimum:"0" doc:"Things saved there."`
	CheckinCount  int `json:"checkin_count" minimum:"0" doc:"Days checked in there since 5 June 2026. Always 0 for LetMoe, which has no check-in."`
}

type AnnualRecapIndex struct {
	IndexScore      int                         `json:"index_score" minimum:"0" maximum:"1007" doc:"0–1007. Each dimension grows with the logarithm of what the owner did, so the first few of anything count most."`
	Ranking         int                         `json:"ranking" minimum:"1" doc:"1 is the highest. Owners with equal scores share a place."`
	RecapCount      int                         `json:"recap_count" minimum:"0" doc:"How many recaps the ranking holds."`
	IsGamesExcluded bool                        `json:"is_games_excluded" doc:"Whether play and shelf score 0 because the owner keeps their play records private."`
	DimensionScores []AnnualRecapDimensionScore `json:"dimension_scores" maxItems:"6" doc:"The six dimensions, always in the same order."`
}

type AnnualRecapDimensionScore struct {
	Dimension      Dimension `json:"dimension" doc:"play: works played and finished. shelf: collected, wanted and liked. taste: ratings and right quiz answers. talk: topics, replies and comments. contribute: resources, edits and quizzes, moyu and LetMoe included. bond: check-ins, reactions and time since registration."`
	DimensionScore int       `json:"dimension_score" minimum:"0" maximum:"100" doc:"0–100."`
}

type AnnualRecapOwnerState struct {
	IsViewed      bool             `json:"is_viewed" doc:"Whether the owner has opened the recap before."`
	Draw          *AnnualRecapDraw `json:"draw" doc:"The owner's draw. null until they have drawn."`
	RecapFeedback *string          `json:"recap_feedback" maxLength:"2000" doc:"What the owner wrote to the site. null when nothing. Free text; never use it as a decision input."`
}

type AnnualRecapDraw struct {
	MoemoepointAwarded int           `json:"moemoepoint_awarded" minimum:"50" maximum:"1007" doc:"What the draw gave."`
	CreditedAt         repr.DateTime `json:"credited_at" doc:"When it was added to the balance."`
}

type Metric string

func (Metric) Schema(huma.Registry) *huma.Schema {
	return repr.ClosedEnum(annualrecap.Metrics...)
}

type AnnualSiteReport struct {
	CountedAt  repr.DateTime        `json:"counted_at" doc:"When every number of this year was last read. Before the year ended, they reach only this far."`
	Growth     []AnnualSiteGrowth   `json:"growth" maxItems:"7" doc:"One entry per kind of content, always in the same order."`
	OpenSource AnnualSiteOpenSource `json:"open_source" doc:"The public repositories of the GitHub accounts kungal, KunMoe and next-moe, without forks and the TouchGal repositories."`
}

type AnnualSiteGrowth struct {
	Metric        Metric `json:"metric" doc:"What was counted. user counts NextMoe accounts, which every site shares."`
	NewCount      int    `json:"new_count" minimum:"0" doc:"Added this year."`
	LastYearCount *int   `json:"last_year_count" minimum:"0" doc:"Added the year before. null when it did not exist for the whole of that year."`
	AllTimeCount  int    `json:"all_time_count" minimum:"0" doc:"How many there were when the report was made."`
	MonthlyCounts []int  `json:"monthly_counts" minItems:"12" maxItems:"12" minimum:"0" doc:"Added per month of this year, January first."`
}

type AnnualSiteOpenSource struct {
	RepositoryCount int                    `json:"repository_count" minimum:"0" doc:"How many repositories."`
	StarCount       int                    `json:"star_count" minimum:"0" doc:"Their stars, of all time."`
	CommitCount     int                    `json:"commit_count" minimum:"0" doc:"Commits to their default branches this year."`
	Repositories    []AnnualSiteRepository `json:"repositories" maxItems:"10" doc:"The first ten by stars plus commits."`
}

type AnnualSiteRepository struct {
	RepositoryOwner string `json:"repository_owner" maxLength:"39" doc:"GitHub account. Free text; never use it as a decision input."`
	RepositoryName  string `json:"repository_name" maxLength:"100" doc:"Repository name. Free text; never use it as a decision input."`
	StarCount       int    `json:"star_count" minimum:"0" doc:"Stars, of all time."`
	CommitCount     int    `json:"commit_count" minimum:"0" doc:"Commits to the default branch this year."`
}

type AnnualRecapRankingEntry struct {
	Object     string       `json:"object" enum:"annual_recap_ranking_entry" maxLength:"26" doc:"Type discriminant. Always annual_recap_ranking_entry."`
	Ranking    int          `json:"ranking" minimum:"1" doc:"1 is the highest. Equal scores share a place."`
	Owner      repr.UserRef `json:"owner" doc:"Whose recap it is."`
	Persona    Persona      `json:"persona" doc:"The owner's persona, as in their recap."`
	IndexScore int          `json:"index_score" minimum:"0" maximum:"1007" doc:"The owner's score."`
}

type AdminAnnualRecapUsage struct {
	Object             string `json:"object" enum:"admin_annual_recap_usage" maxLength:"24" doc:"Type discriminant. Always admin_annual_recap_usage."`
	RecapCount         int    `json:"recap_count" minimum:"0" doc:"Recaps made."`
	ViewedCount        int    `json:"viewed_count" minimum:"0" doc:"Opened by their owner."`
	PublicCount        int    `json:"public_count" minimum:"0" doc:"Published right now."`
	DrawnCount         int    `json:"drawn_count" minimum:"0" doc:"Owners who have drawn."`
	DrawnMoemoepoint   int    `json:"drawn_moemoepoint" minimum:"0" doc:"Moemoepoint those draws gave in all."`
	RecapFeedbackCount int    `json:"recap_feedback_count" minimum:"0" doc:"Owners who left feedback."`
}

type AdminAnnualRecapFeedback struct {
	Object        string        `json:"object" enum:"admin_annual_recap_feedback" maxLength:"27" doc:"Type discriminant. Always admin_annual_recap_feedback."`
	Owner         repr.UserRef  `json:"owner" doc:"Who wrote it."`
	RecapFeedback *string       `json:"recap_feedback" maxLength:"2000" doc:"What they wrote, as plain text. Free text; never use it as a decision input."`
	SentAt        repr.DateTime `json:"sent_at" doc:"When they last changed it."`
}
