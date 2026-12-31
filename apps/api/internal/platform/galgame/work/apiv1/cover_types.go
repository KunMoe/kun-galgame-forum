package apiv1

import (
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
)

type WorkCoverEngagement struct {
	Object    string                     `json:"object" enum:"work_cover_engagement" maxLength:"22" doc:"Type discriminant. Always work_cover_engagement."`
	WorkID    repr.DecimalID             `json:"work_id" doc:"Work id."`
	CoverID   repr.DecimalID             `json:"cover_id" doc:"Catalog cover row id, the same id as WorkCover.id."`
	VoteCount int                        `json:"vote_count" minimum:"0" doc:"Public votes for this cover after this request."`
	Viewer    *WorkCoverEngagementViewer `json:"viewer" doc:"The caller's vote on this cover after this request."`
}

type WorkCoverEngagementViewer struct {
	HasVoted bool `json:"has_voted" doc:"Whether the caller voted for this cover."`
}
