package apiv1

import (
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/message/notifytype"

	"github.com/danielgtaylor/huma/v2"
)

type Me struct {
	Object                  string         `json:"object" enum:"me" maxLength:"2" doc:"Type discriminant. Always me."`
	ID                      repr.DecimalID `json:"id" doc:"The caller's user id. JSON string of a decimal integer."`
	Moemoepoint             int            `json:"moemoepoint" minimum:"-2147483648" doc:"The caller's moemoepoint balance as this forum last cached it from OAuth. It can lag the live balance. It can be negative."`
	HasCheckedInToday       bool           `json:"has_checked_in_today" doc:"Whether the caller has already checked in on the current Asia/Shanghai calendar day."`
	HasUnreadMessages       bool           `json:"has_unread_messages" doc:"Whether the caller has an unread notification of a type they have not muted, or, until direct messages moved to NextMoe chat, an unread private message while private messages are not muted. After the move this field no longer counts direct messages: their unread state is NextMoe chat's, at /api/v1/chat/state."`
	IsCreator               bool           `json:"is_creator" doc:"Whether the caller holds the creator role, including via a site role."`
	ToolsetUploadTodayBytes int64          `json:"toolset_upload_today_bytes" minimum:"0" doc:"Bytes of toolset uploads counted against the caller today."`
	UnviewedAnnualRecapYear *int           `json:"unviewed_annual_recap_year" minimum:"1970" maximum:"9999" doc:"The newest year the caller has an annual recap for and has not opened it. null when there is none."`
}

type CheckIn struct {
	Object             string            `json:"object" enum:"check_in" maxLength:"8" doc:"Type discriminant. Always check_in."`
	CheckInDate        repr.CalendarDate `json:"check_in_date" doc:"Asia/Shanghai calendar day this check-in is for."`
	MoemoepointAwarded int               `json:"moemoepoint_awarded" minimum:"0" maximum:"7" doc:"Moemoepoint credited for this check-in. Zero when the determined reward is zero."`
	Moemoepoint        int               `json:"moemoepoint" minimum:"-2147483648" doc:"The caller's moemoepoint balance as this forum last cached it after the check-in. It can be negative."`
}

type MoemoepointReason string

func (MoemoepointReason) Schema(huma.Registry) *huma.Schema {
	s := repr.OpenEnum("moemoepoint_reason", 40)
	s.Pattern = `^[a-z][a-z0-9_]{0,39}$`
	s.Description = "Moemoepoint ledger reason token. The vocabulary grows; show an unknown token with a localized fallback."
	return s
}

type MoemoepointEntry struct {
	Object    string            `json:"object" enum:"moemoepoint_entry" maxLength:"17" doc:"Type discriminant. Always moemoepoint_entry."`
	ID        repr.DecimalID    `json:"id" doc:"Ledger entry id. JSON string of a decimal integer."`
	Delta     int               `json:"delta" minimum:"-2147483648" doc:"Signed change. Negative when moemoepoint was deducted."`
	Reason    MoemoepointReason `json:"reason" doc:"Ledger reason token."`
	Ref       string            `json:"ref" maxLength:"80" doc:"Triggering entity reference as stored upstream. Empty string when none. Free text; never use it as a decision input. Ids in it can be stale (a work renumbered on 2026-09-23) or name a row that is not the subject (an upvote); use ref_path."`
	RefPath   *string           `json:"ref_path" pattern:"^/" maxLength:"512" doc:"In-site web path of what the entry is about, resolved by the forum: a topic, a reply, a work, a quiz or a toolset. null when the entry names nothing this forum can link, came from another site or the account center, or its subject no longer exists. Link with this, never by parsing ref."`
	CreatedAt repr.DateTime     `json:"created_at" doc:"When the ledger entry was written."`
	Source    string            `json:"source" enum:"this_site,account_center,other_site" maxLength:"14" doc:"Who issued the entry: this_site, account_center (the OAuth account service itself, e.g. a rename charge or an admin adjustment), or other_site. Closed."`
}

type AccountPrices struct {
	Object     string `json:"object" enum:"account_prices" maxLength:"14" doc:"Type discriminant. Always account_prices."`
	RenameCost *int   `json:"rename_cost" minimum:"0" doc:"Moemoepoints the account center charges for a username change; 0 means renaming is free. null when the account center does not publish the price or cannot be reached; say that it costs moemoepoints without a number."`
}

type Preferences struct {
	Object    string         `json:"object" enum:"preferences" maxLength:"11" doc:"Type discriminant. Always preferences."`
	Doc       map[string]any `json:"doc" doc:"Cloud preference document. A JSON object."`
	Version   int            `json:"version" minimum:"0" doc:"Document version. Zero when the namespace has never been written."`
	WrittenAt *repr.DateTime `json:"written_at" doc:"When the document was last written. null when it has never been written."`
}

type NsfwDisplay struct {
	Object      string `json:"object" enum:"nsfw_display" maxLength:"12" doc:"Type discriminant. Always nsfw_display."`
	NsfwDisplay string `json:"nsfw_display" enum:"hide,blur,show" maxLength:"4" doc:"How adult content is shown: hide, blur, or show."`
}

type MyProfile struct {
	Object string         `json:"object" enum:"user" maxLength:"4" doc:"Type discriminant. Always user."`
	ID     repr.DecimalID `json:"id" doc:"The caller's user id. JSON string of a decimal integer."`
	Name   *string        `json:"name" maxLength:"64" doc:"Display name. null when the account no longer exists; show a localized label. Free text; never use it as a decision input."`
	Avatar *repr.Image    `json:"avatar" doc:"Avatar image. null when the account has no image-service hash."`
	Bio    *string        `json:"bio" maxLength:"107" doc:"Profile bio as stored. Empty string when none. Free text; never use it as a decision input."`
}

type CreatorEligibility struct {
	IsEligible                    bool `json:"is_eligible" doc:"Whether the caller currently meets at least one creator-application threshold."`
	MergedPrCount                 int  `json:"merged_pr_count" minimum:"0" doc:"Merged catalog edit proposals attributed to the caller."`
	PublishedGalgameCount         int  `json:"published_galgame_count" minimum:"0" doc:"Galgames the caller owns that are published."`
	LongReviewCount               int  `json:"long_review_count" minimum:"0" doc:"Galgame ratings by the caller whose short summary is at least 100 characters."`
	Moemoepoint                   int  `json:"moemoepoint" minimum:"-2147483648" doc:"Live OAuth moemoepoint balance used for eligibility. It can be negative."`
	RequiredMergedPrCount         int  `json:"required_merged_pr_count" minimum:"0" doc:"Merged-proposal count that by itself makes the caller eligible."`
	RequiredPublishedGalgameCount int  `json:"required_published_galgame_count" minimum:"0" doc:"Published-galgame count that by itself makes the caller eligible."`
	RequiredLongReviewCount       int  `json:"required_long_review_count" minimum:"0" doc:"Long-review count that by itself makes the caller eligible."`
	RequiredMoemoepoint           int  `json:"required_moemoepoint" minimum:"0" doc:"Moemoepoint balance that by itself makes the caller eligible."`
}

type CreatorApplication struct {
	Object        string         `json:"object" enum:"creator_application" maxLength:"20" doc:"Type discriminant. Always creator_application."`
	ID            repr.DecimalID `json:"id" doc:"Application id. JSON string of a decimal integer."`
	State         string         `json:"state" enum:"pending,approved,declined" maxLength:"8" doc:"Application lifecycle state."`
	Statement     string         `json:"statement" maxLength:"1000" doc:"Applicant statement as stored. Empty string when none. Free text; never use it as a decision input."`
	DeclineReason *string        `json:"decline_reason" maxLength:"500" doc:"Reason the application was declined. null when it was not declined. Free text; never use it as a decision input."`
	CreatedAt     repr.DateTime  `json:"created_at" doc:"When the application was submitted."`
	ReviewedAt    *repr.DateTime `json:"reviewed_at" doc:"When the application was reviewed. null while it is pending."`
}

type CreatorStatus struct {
	Object      string              `json:"object" enum:"creator_status" maxLength:"14" doc:"Type discriminant. Always creator_status."`
	IsCreator   bool                `json:"is_creator" doc:"Whether the caller already holds the creator role."`
	Eligibility CreatorEligibility  `json:"eligibility" doc:"Current eligibility snapshot."`
	Application *CreatorApplication `json:"application" doc:"The caller's latest creator application. null when they have never applied."`
}

type UserRole string

var displayRoles = []string{"creator", "moderator", "admin", "ren"}

// Same vocabulary as the topic ACL's roles: G8 holds every `roles` property in
// the spec to one schema, and these four are all the profile badges show.
func (UserRole) Schema(huma.Registry) *huma.Schema {
	n := 9
	enum := make([]any, len(displayRoles))
	for i, r := range displayRoles {
		enum[i] = r
	}
	return &huma.Schema{
		Type:        huma.TypeString,
		Enum:        enum,
		MaxLength:   &n,
		Description: "Role shown as a profile badge. Display only; never a permission check.",
	}
}

type UserProfile struct {
	Object      string            `json:"object" enum:"user" maxLength:"4" doc:"Type discriminant. Always user."`
	ID          repr.DecimalID    `json:"id" doc:"User id. JSON string of a decimal integer."`
	Name        *string           `json:"name" maxLength:"64" doc:"Display name. null when the account no longer exists; show a localized label. Free text; never use it as a decision input."`
	Avatar      *repr.Image       `json:"avatar" doc:"Avatar image. null when the account has no image-service hash."`
	AvatarFrame *repr.AvatarFrame `json:"avatar_frame" doc:"The avatar frame the user wears on this forum; a change can take up to ten minutes to show. null when none."`
	Bio         *string           `json:"bio" maxLength:"107" doc:"Profile bio as stored. Empty string when none. Free text; never use it as a decision input."`
	AboutHTML   *string           `json:"about_html" maxLength:"65536" doc:"The owner's profile introduction as HTML the account service rendered from Markdown and sanitized when it was written; render it as is, do not parse or escape it. null unless the owner holds the profile-about perk and has written one. Free text; never use it as a decision input."`
	Roles       []UserRole        `json:"roles" maxItems:"4" doc:"Badge roles among creator, moderator, admin and ren, including site roles. Other account roles are not listed. Display only; never a permission check. Empty array if none."`
	CreatedAt   repr.DateTime     `json:"created_at" doc:"When the account was registered. Taken from the account service; falls back to when the user first appeared on this forum if that timestamp cannot be parsed."`
	Moemoepoint int               `json:"moemoepoint" minimum:"-2147483648" doc:"The user's moemoepoint balance as this forum last cached it from OAuth. It can lag the live balance. It can be negative. Public on this face."`
	Counts      UserCounts        `json:"counts" doc:"Public activity counts for this user."`
}

type UserCounts struct {
	TopicCount                 int  `json:"topic_count" minimum:"0" doc:"Topics the user authored that are not hidden."`
	PollCount                  int  `json:"poll_count" minimum:"0" doc:"Polls the user created."`
	LotteryCount               int  `json:"lottery_count" minimum:"0" doc:"Lotteries the user created."`
	ReplyCount                 int  `json:"reply_count" minimum:"0" doc:"Replies the user authored that are not hidden."`
	TopicCommentCount          int  `json:"topic_comment_count" minimum:"0" doc:"Topic comments the user authored that are not hidden."`
	CommunityCommentCount      *int `json:"community_comment_count" minimum:"0" doc:"Visible posts on community comment walls. null when the community service is unavailable and there is no cached value."`
	PublishedGalgameCount      int  `json:"published_galgame_count" minimum:"0" doc:"Galgames the user has published. May be 0 when the catalog is unavailable."`
	ContributedGalgameCount    int  `json:"contributed_galgame_count" minimum:"0" doc:"Galgames the user has contributed an edit to. May be 0 when the catalog is unavailable."`
	PublishedGalgameTodayCount int  `json:"published_galgame_today_count" minimum:"0" doc:"Galgames the user published today by the galgame-domain clock, leaving out works the catalog does not show (deleted or hidden). May be 0 when the catalog is unavailable."`
	GalgameRatingCount         int  `json:"galgame_rating_count" minimum:"0" doc:"Galgame ratings the user authored, leaving out ratings on works the catalog does not show (deleted or hidden)."`
	GalgameResourceCount       int  `json:"galgame_resource_count" minimum:"0" doc:"Galgame resources the user authored, leaving out resources on works the catalog does not show (deleted or hidden)."`
	ToolsetCount               int  `json:"toolset_count" minimum:"0" doc:"Toolsets the user authored."`
	ToolsetResourceCount       int  `json:"toolset_resource_count" minimum:"0" doc:"Toolset resources the user authored."`
	ReceivedUpvoteCount        int  `json:"received_upvote_count" minimum:"0" doc:"Upvotes on topics the user authored."`
	ReceivedLikeCount          int  `json:"received_like_count" minimum:"0" doc:"Likes on topics the user authored."`
	ReceivedDislikeCount       int  `json:"received_dislike_count" minimum:"0" doc:"Dislikes on topics the user authored."`
	TopicTodayCount            int  `json:"topic_today_count" minimum:"0" doc:"Topics the user authored on the current Asia/Shanghai calendar day."`
	FollowerCount              *int `json:"follower_count" minimum:"0" doc:"Accounts that follow this user. null when the community service is unavailable."`
	FollowingCount             *int `json:"following_count" minimum:"0" doc:"Accounts this user follows. null when the community service is unavailable."`
}

type MutedType string

func (MutedType) Schema(huma.Registry) *huma.Schema {
	types := notifytype.All()
	values := make([]string, 0, len(types)+1)
	for _, t := range types {
		values = append(values, string(t))
	}
	values = append(values, notifytype.KeyChat)
	s := repr.ClosedEnum(values...)
	s.Description = "Notification type the caller has muted. Closed vocabulary of v1 tokens plus chat for private messages."
	return s
}

type NotificationPreferences struct {
	Object     string      `json:"object" enum:"notification_preferences" maxLength:"24" doc:"Type discriminant. Always notification_preferences."`
	MutedTypes []MutedType `json:"muted_types" maxItems:"28" uniqueItems:"true" doc:"Notification types the caller has muted. Empty array if none."`
}
