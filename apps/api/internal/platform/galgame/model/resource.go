package model

import "kun-galgame-api/internal/platform/galgame/resource/repository/sqlcgen"

type (
	GalgameResource     = sqlcgen.GalgameResource
	GalgameResourceLink = sqlcgen.GalgameResourceLink
)

// UserResources asks for the resources a user published, or liked.
type UserResources struct {
	UserID      int
	Relation    string
	State       string
	IncludeNSFW bool
}
