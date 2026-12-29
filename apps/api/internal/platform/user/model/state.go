package model

import "time"

// KungalUserState is what this site keeps about an account. The account itself
// is OAuth's.
type KungalUserState struct {
	UserID                  int
	Moemoepoint             int
	DailyCheckIn            int
	DailyImageCount         int
	DailyToolsetUploadCount int
	DailyToolsetUploadBytes int64
	MutedNotificationTypes  []string
	CreatedAt               time.Time
}
