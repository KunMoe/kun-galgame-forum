package model

import "time"

type GalgameLocal struct {
	ID                       int        `gorm:"primaryKey" json:"id"`
	View                     int        `gorm:"default:0" json:"view"`
	LikeCount                int        `gorm:"column:like_count;default:0" json:"like_count"`
	FavoriteCount            int        `gorm:"column:favorite_count;default:0" json:"favorite_count"`
	ResourceCount            int        `gorm:"column:resource_count;default:0" json:"resource_count"`
	CommentCount             int        `gorm:"column:comment_count;default:0" json:"comment_count"`
	ContributorCount         int        `gorm:"column:contributor_count;default:0" json:"contributor_count"`
	RatingCount              int        `gorm:"column:rating_count;default:0" json:"rating_count"`
	ReleaseDate              *time.Time `gorm:"column:release_date" json:"release_date"`
	ReleaseDateSyncedAt      *time.Time `gorm:"column:release_date_synced_at" json:"-"`
	CreatedAt                time.Time  `gorm:"column:created" json:"created"`
	UpdatedAt                time.Time  `gorm:"column:updated" json:"updated"`
	ResourceUpdateTime       time.Time  `gorm:"column:resource_update_time;autoCreateTime" json:"resource_update_time"`
	ResourcePublishBanned    bool       `gorm:"column:resource_publish_banned;default:false" json:"resource_publish_banned"`
	ResourcePublishBanReason *string    `gorm:"column:resource_publish_ban_reason" json:"resource_publish_ban_reason"`
	Published                bool       `gorm:"column:published;not null" json:"published"`
	ContentLimit             *string    `gorm:"column:content_limit" json:"content_limit"`
	OriginalLanguage         *string    `gorm:"column:original_language" json:"-"`
	CreatorUserID            *int       `gorm:"column:creator_user_id" json:"creator_user_id"`
}

func (GalgameLocal) TableName() string { return "galgame" }
