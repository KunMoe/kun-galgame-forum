package repository

import (
	"gorm.io/gorm"

	draftModel "kun-galgame-api/internal/platform/topic/draft/model"
)

type TopicDraftRepository struct {
	db *gorm.DB
}

func NewTopicDraftRepository(db *gorm.DB) *TopicDraftRepository {
	return &TopicDraftRepository{db: db}
}

func (r *TopicDraftRepository) CountByUser(userID int) (int64, error) {
	var n int64
	err := r.db.Model(&draftModel.TopicDraft{}).Where("user_id = ?", userID).Count(&n).Error
	return n, err
}

func (r *TopicDraftRepository) Create(d *draftModel.TopicDraft) error {
	return r.db.Create(d).Error
}

func (r *TopicDraftRepository) GetByIDForUser(id, userID int) (*draftModel.TopicDraft, error) {
	var d draftModel.TopicDraft
	if err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&d).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *TopicDraftRepository) DeleteForUser(id, userID int) (int64, error) {
	res := r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&draftModel.TopicDraft{})
	return res.RowsAffected, res.Error
}
