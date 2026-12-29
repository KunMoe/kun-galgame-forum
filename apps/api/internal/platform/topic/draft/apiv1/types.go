package apiv1

import (
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/topic/apiv1"
	"kun-galgame-api/internal/platform/topic/topicrepr"
)

type TopicDraft struct {
	Object               string                  `json:"object" enum:"topic_draft" maxLength:"11" doc:"Type discriminant. Always topic_draft."`
	ID                   repr.DecimalID          `json:"id" doc:"Draft id. JSON string of a decimal integer."`
	Title                string                  `json:"title" maxLength:"233" doc:"Draft title as stored, empty string when the author has not written one. Free text; never use it as a decision input."`
	ContentMarkdown      string                  `json:"content_markdown" maxLength:"100007" doc:"Draft body as Markdown source, stored as sent. Empty string when the author has not written one. Free text; never use it as a decision input."`
	Category             *string                 `json:"category" enum:"galgame,technique,others" maxLength:"9" doc:"Deprecated: the section decides a topic's category. The category the draft was saved with; null when none."`
	Sections             []topicrepr.SectionSlug `json:"sections" maxItems:"3" doc:"The chosen section as a one-item array of a current key. Empty array if none."`
	IsNSFW               bool                    `json:"is_nsfw" doc:"Whether the author marked the draft NSFW."`
	IsEntityCoverBlurred bool                    `json:"is_entity_cover_blurred" doc:"Whether the author asked to blur entity card covers; see createTopic."`
	CoverImageHashes     []apiv1.ImageHash       `json:"cover_image_hashes" maxItems:"9" doc:"Cover images by image-service hash, in stored order. Tokens that do not parse are skipped. Empty array if none."`
	Polls                []TopicDraftPoll        `json:"polls" maxItems:"30" doc:"Polls the author attached, in order. The web creates them on the topic right after createTopic. Empty array if none."`
	Lotteries            []TopicDraftLottery     `json:"lotteries" maxItems:"10" doc:"Lotteries the author attached, in order, without redemption codes. The web creates them on the topic right after createTopic. Empty array if none."`
	CreatedAt            repr.DateTime           `json:"created_at" doc:"Creation time."`
	UpdatedAt            repr.DateTime           `json:"updated_at" doc:"Last write time. A draft is never rewritten, so it equals created_at for every draft written by this API."`
}

type TopicDraftSummary struct {
	Object    string         `json:"object" enum:"topic_draft_summary" maxLength:"19" doc:"Type discriminant. Always topic_draft_summary."`
	ID        repr.DecimalID `json:"id" doc:"Draft id. JSON string of a decimal integer."`
	Title     string         `json:"title" maxLength:"233" doc:"Draft title as stored, empty string when the author has not written one. Free text; never use it as a decision input."`
	Summary   string         `json:"summary" maxLength:"120" doc:"First 120 characters of the body as stored: raw Markdown, image tokens included, cut without regard for word or token boundaries. Free text; never use it as a decision input."`
	CreatedAt repr.DateTime  `json:"created_at" doc:"Creation time."`
	UpdatedAt repr.DateTime  `json:"updated_at" doc:"Last write time."`
}

type TopicDraftCreate struct {
	Title                string                  `json:"title" required:"false" maxLength:"233" doc:"Draft title. Stored as sent. Free text; never use it as a decision input."`
	ContentMarkdown      string                  `json:"content_markdown" required:"false" maxLength:"100007" doc:"Draft body as Markdown source. Stored as sent. Free text; never use it as a decision input."`
	Category             *string                 `json:"category,omitempty" enum:"galgame,technique,others" maxLength:"9" doc:"Deprecated and stored only for older clients: the section decides a topic's category."`
	Sections             []topicrepr.SectionSlug `json:"sections" required:"false" maxItems:"3" uniqueItems:"true" doc:"The chosen section as a one-item array. A retired key is stored as its successor, items after the first are dropped, and an empty list is allowed: a draft is unfinished by definition."`
	IsNSFW               bool                    `json:"is_nsfw" required:"false" doc:"Whether to mark the draft NSFW. Defaults to false."`
	IsEntityCoverBlurred bool                    `json:"is_entity_cover_blurred" required:"false" doc:"Whether to ask that entity card covers be blurred; see createTopic. Defaults to false."`
	CoverImageHashes     []apiv1.ImageHash       `json:"cover_image_hashes" required:"false" maxItems:"9" uniqueItems:"true" doc:"Cover images by image-service hash, in display order. Unlike createTopic, nothing is derived from the body."`
	Polls                []TopicDraftPoll        `json:"polls" required:"false" maxItems:"30" doc:"Polls attached to the draft, in order. Stored as sent; nothing is created."`
	Lotteries            []TopicDraftLottery     `json:"lotteries" required:"false" maxItems:"10" doc:"Lotteries attached to the draft, in order. Stored as sent; nothing is created and no moemoepoint is held. Redemption codes are not accepted: a draft has no field for them."`
}
