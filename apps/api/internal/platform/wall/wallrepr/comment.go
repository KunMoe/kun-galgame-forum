package wallrepr

import (
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/content"

	"github.com/danielgtaylor/huma/v2"
)

type SubjectType string

var subjectTypes = []any{"galgame", "galgame_rating", "galgame_resource", "galgame_quiz", "galgame_walkthrough", "toolset", "website", "collection"}

func (SubjectType) Schema(huma.Registry) *huma.Schema {
	n := 19
	return &huma.Schema{
		Type:        huma.TypeString,
		Enum:        subjectTypes,
		MaxLength:   &n,
		Description: "Kind of page whose comment wall this is.",
	}
}

type WallComment struct {
	Object              string                  `json:"object" enum:"wall_comment" maxLength:"12" doc:"Type discriminant. Always wall_comment."`
	ID                  repr.DecimalID          `json:"id" doc:"Wall comment id. JSON string of a decimal integer. Its own id space, unrelated to topic comments."`
	SubjectType         SubjectType             `json:"subject_type" doc:"Kind of page whose wall the comment is on."`
	SubjectID           repr.DecimalID          `json:"subject_id" doc:"Id of that page: a galgame, rating, resource, quiz, toolset or website id, by subject_type."`
	ParentCommentID     *repr.DecimalID         `json:"parent_comment_id" doc:"Id of the wall comment this one answers. null for a top-level comment. The parent may be absent from a list."`
	RootCommentID       *repr.DecimalID         `json:"root_comment_id" doc:"Id of the top-level comment this one's reply chain starts from. null for a top-level comment. Clients that draw two levels group by it."`
	Author              repr.UserRef            `json:"author" doc:"Comment author."`
	Addressee           *repr.UserRef           `json:"addressee" doc:"The user the comment is addressed to: the parent comment's author for a reply, the rating's author for a top-level comment on a rating wall, null otherwise."`
	State               string                  `json:"state" enum:"visible,held,deleted" maxLength:"7" doc:"visible: shown to everyone. held: waiting for review, shown only to its author. deleted: a tombstone kept so replies keep their parent; content is an empty document."`
	Content             content.ContentDocument `json:"content" doc:"Comment body as a node tree. An empty document when state is deleted."`
	LikeCount           int                     `json:"like_count" minimum:"0" doc:"Like count."`
	CreatedAt           repr.DateTime           `json:"created_at" doc:"Creation time."`
	EditedAt            *repr.DateTime          `json:"edited_at" doc:"Time of the latest edit. null when never edited."`
	IsEditedByModerator bool                    `json:"is_edited_by_moderator" doc:"Whether the latest edit was made by staff rather than the author."`
	Viewer              *WallCommentViewer      `json:"viewer" doc:"The caller's own state on this comment. null for an anonymous caller."`
}

type WallCommentViewer struct {
	HasLiked  bool `json:"has_liked" doc:"Whether the caller liked the comment."`
	CanEdit   bool `json:"can_edit" doc:"Whether the caller may edit the comment: its author, or staff holding this wall's edit permission. Requests authenticated with a Bearer token never carry staff powers. Always false on a tombstone."`
	CanDelete bool `json:"can_delete" doc:"Whether the caller may delete the comment: its author, staff holding this wall's delete permission, or the owner of the page the wall belongs to (a resource's publisher, a toolset's owner, a quiz's author, a rating's author). Always false on a tombstone."`
	CanLike   bool `json:"can_like" doc:"Whether the caller may like the comment: anyone but its author, unless it is a tombstone."`
	CanFlag   bool `json:"can_flag" doc:"Whether the caller may flag the comment: anyone but its author, unless it is a tombstone."`
}
