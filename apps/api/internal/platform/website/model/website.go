// Package model names the website directory's rows. sqlc writes the types from
// the schema.
package model

import "kun-galgame-api/internal/platform/website/repository/sqlcgen"

type (
	GalgameWebsite         = sqlcgen.GalgameWebsite
	GalgameWebsiteCategory = sqlcgen.GalgameWebsiteCategory
	GalgameWebsiteTagGroup = sqlcgen.GalgameWebsiteTagGroup
	GalgameWebsiteTag      = sqlcgen.GalgameWebsiteTag
)
