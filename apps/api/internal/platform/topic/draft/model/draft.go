package model

import (
	"kun-galgame-api/internal/platform/topic/draft/repository/sqlcgen"
	"kun-galgame-api/internal/platform/topic/tokens"
)

type (
	TopicDraft  = sqlcgen.TopicDraft
	StringSlice = tokens.List
)
