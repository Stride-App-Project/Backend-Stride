package repository

import (
	"gorm.io/gorm"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
)

type ActivityRepository struct {
	db *gorm.DB
}

func NewActivityRepository(db *gorm.DB) *ActivityRepository {
	return &ActivityRepository{db: db}
}

func (r *ActivityRepository) Create(a *model.Activity) error {
	return r.db.Create(a).Error
}

// Riwayat milik satu user, terbaru dulu. Kolom route tidak diambil supaya ringan.
func (r *ActivityRepository) ListByUser(userID uint, limit, offset int) ([]model.Activity, error) {
	var items []model.Activity
	err := r.db.
		Omit("route").
		Where("user_id = ?", userID).
		Order("started_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&items).Error
	return items, err
}

// Detail satu aktivitas, hanya kalau milik user tersebut.
func (r *ActivityRepository) FindByIDAndUser(id, userID uint) (*model.Activity, error) {
	var a model.Activity
	if err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}
