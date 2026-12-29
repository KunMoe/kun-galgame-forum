package repository

import (
	"time"

	"gorm.io/gorm"
)

type ResourceDeletion struct {
	ID         int64            `gorm:"column:id;primaryKey"`
	ResourceID int              `gorm:"column:resource_id"`
	WorkID     int              `gorm:"column:work_id"`
	UploaderID int              `gorm:"column:uploader_id"`
	ActorID    int              `gorm:"column:actor_id"`
	Reason     *string          `gorm:"column:reason"`
	Snapshot   ResourceSnapshot `gorm:"column:snapshot;serializer:json"`
	CreatedAt  time.Time        `gorm:"column:created_at"`
}

func (ResourceDeletion) TableName() string { return "galgame_resource_deletion" }

type ResourceSnapshot struct {
	Type    string    `json:"type"`
	Title   string    `json:"title"`
	Size    string    `json:"size"`
	Note    string    `json:"note"`
	Created time.Time `json:"created"`
	Links   []string  `json:"links"`
}

func (s *ResourceV1Store) RecordDeletion(tx *gorm.DB, resourceID, actorID int, reason *string) error {
	return tx.Exec(`INSERT INTO galgame_resource_deletion (resource_id, work_id, uploader_id, actor_id, reason, snapshot)
		SELECT r.id, r.work_id, r.user_id, ?, ?, to_jsonb(r) || jsonb_build_object('links', COALESCE(
			(SELECT jsonb_agg(l.url ORDER BY l.id) FROM galgame_resource_link l WHERE l.galgame_resource_id = r.id),
			'[]'::jsonb))
		FROM galgame_resource r WHERE r.id = ?`, actorID, reason, resourceID).Error
}

func (s *ResourceV1Store) ListDeletions(uploaderID, workID, offset, limit int) ([]ResourceDeletion, int64, error) {
	filtered := func() *gorm.DB {
		q := s.db.Model(&ResourceDeletion{})
		if uploaderID > 0 {
			q = q.Where("uploader_id = ?", uploaderID)
		}
		if workID > 0 {
			q = q.Where("work_id = ?", workID)
		}
		return q
	}
	var total int64
	if err := filtered().Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []ResourceDeletion
	err := filtered().Order("created_at DESC, id DESC").Offset(offset).Limit(limit).Find(&rows).Error
	return rows, total, err
}
