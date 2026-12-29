package apiv1

import (
	"kun-galgame-api/internal/infrastructure/httpapi/collect"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/wall/wallrepr"
)

type WallCommentSource struct {
	Object          string         `json:"object" enum:"wall_comment_source" maxLength:"19" doc:"Type discriminant. Always wall_comment_source."`
	WallCommentID   repr.DecimalID `json:"wall_comment_id" doc:"Id of the wall comment."`
	ContentMarkdown string         `json:"content_markdown" maxLength:"10000" doc:"Comment body as the stored Markdown source. Free text; never use it as a decision input."`
}

type WallCommentCreate struct {
	SubjectType     wallrepr.SubjectType `json:"subject_type" doc:"Kind of page whose wall to comment on."`
	SubjectID       repr.DecimalID       `json:"subject_id" doc:"Id of that page."`
	ContentMarkdown string               `json:"content_markdown" minLength:"1" maxLength:"5000" doc:"Comment body as Markdown source. The wall sets the real limit: 5000 characters on a galgame, 1314 on a rating, 1007 elsewhere, counted on the value as sent. A body of only whitespace is refused as TOO_SHORT. Free text; never use it as a decision input."`
	ParentCommentID *repr.DecimalID      `json:"parent_comment_id" required:"false" doc:"Id of a comment on the same wall that this one answers. Absent or null for a top-level comment."`
}

type WallCommentPatch struct {
	ContentMarkdown string `json:"content_markdown" minLength:"1" maxLength:"5000" doc:"New body as Markdown source, checked as in createWallComment. Free text; never use it as a decision input."`
}

type WallCommentFlag struct {
	FlagReason string  `json:"flag_reason" enum:"spam,abuse,off_topic,other,nsfw_mislabel" maxLength:"13" doc:"Why the comment is flagged."`
	Note       *string `json:"note" required:"false" maxLength:"500" doc:"Free-text note for the moderators. Absent or null for none. Free text; never use it as a decision input."`
}

type listInput struct {
	collect.Page
	SubjectType wallrepr.SubjectType `query:"subject_type" required:"true" doc:"Kind of page whose wall to list."`
	SubjectID   string               `query:"subject_id" required:"true" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Id of that page."`
}

type listOutput struct {
	Body repr.List[wallrepr.WallComment]
}

type createInput struct {
	Body WallCommentCreate
}

type createOutput struct {
	Location string `header:"Location" format:"uri-reference" maxLength:"64" doc:"Absolute path of the new comment, such as /api/v1/wall-comments/10523."`
	Body     wallrepr.WallComment
}

type commentInput struct {
	WallCommentID string `path:"wall_comment_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Wall comment id."`
}

type updateInput struct {
	WallCommentID string `path:"wall_comment_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Wall comment id."`
	Body          WallCommentPatch
}

type flagInput struct {
	WallCommentID string `path:"wall_comment_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Wall comment id."`
	Body          WallCommentFlag
}

type commentOutput struct {
	Body wallrepr.WallComment
}

type sourceOutput struct {
	Body WallCommentSource
}
