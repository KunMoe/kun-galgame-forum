// Package model names the toolset rows. sqlc writes the types from the schema.
package model

import "kun-galgame-api/internal/platform/toolset/repository/sqlcgen"

type (
	GalgameToolset         = sqlcgen.GalgameToolset
	GalgameToolsetResource = sqlcgen.GalgameToolsetResource
	ToolsetUpload          = sqlcgen.ToolsetUpload
)
