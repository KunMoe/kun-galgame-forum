// Package model names the topic rows. sqlc writes the types from the schema.
package model

import (
	"time"

	"kun-galgame-api/internal/platform/topic/repository/sqlcgen"
	"kun-galgame-api/internal/platform/topic/tokens"
)

type (
	Topic             = sqlcgen.Topic
	TopicReply        = sqlcgen.TopicReply
	TopicComment      = sqlcgen.TopicComment
	TopicAccessGrant  = sqlcgen.TopicAccessGrant
	TopicSubscription = sqlcgen.TopicSubscription

	ImageTokens = tokens.List
)

const (
	SubscriptionWatching = "watching"
	SubscriptionNormal   = "normal"
	SubscriptionMuted    = "muted"
)

// A window of 0 has no limit: the zero time is older than every topic.
func BumpCutoff(now time.Time, windowMonths int) time.Time {
	if windowMonths <= 0 {
		return time.Time{}
	}
	return now.AddDate(0, -windowMonths, 0)
}
