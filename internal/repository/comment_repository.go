package repository

import (
	"gorm.io/gorm"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
)

type CommentRepository struct {
	db *gorm.DB
}

func NewCommentRepository(db *gorm.DB) *CommentRepository {
	return &CommentRepository{db: db}
}

func (r *CommentRepository) Create(c *model.Comment) error {
	return r.db.Create(c).Error
}

func (r *CommentRepository) FindByID(id uint) (*model.Comment, error) {
	var c model.Comment
	if err := r.db.First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CommentRepository) Delete(id uint) error {
	return r.db.Delete(&model.Comment{}, id).Error
}

// Komentar sebuah aktivitas, yang paling lama dulu (urutan percakapan).
func (r *CommentRepository) ListByActivity(activityID uint, limit, offset int) ([]model.Comment, error) {
	var items []model.Comment
	err := r.db.
		Where("activity_id = ?", activityID).
		Order("created_at ASC, id ASC").
		Limit(limit).
		Offset(offset).
		Find(&items).Error
	return items, err
}

// Jumlah komentar untuk banyak aktivitas sekaligus (satu query).
func (r *CommentRepository) CountByActivities(ids []uint) (map[uint]int64, error) {
	result := make(map[uint]int64, len(ids))
	if len(ids) == 0 {
		return result, nil
	}

	var rows []countRow
	err := r.db.Model(&model.Comment{}).
		Select("activity_id, COUNT(*) AS n").
		Where("activity_id IN ?", ids).
		Group("activity_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ActivityID] = row.N
	}
	return result, nil
}
