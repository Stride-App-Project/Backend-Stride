package repository

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
)

type LikeRepository struct {
	db *gorm.DB
}

func NewLikeRepository(db *gorm.DB) *LikeRepository {
	return &LikeRepository{db: db}
}

// Create aman dipanggil berulang: kalau sudah menyukai, tidak error dan tidak dobel.
// Mengembalikan true kalau barisnya benar-benar baru dibuat.
func (r *LikeRepository) Create(userID, activityID uint) (bool, error) {
	l := &model.Like{UserID: userID, ActivityID: activityID}
	res := r.db.Clauses(clause.OnConflict{DoNothing: true}).Create(l)
	return res.RowsAffected > 0, res.Error
}

// Delete aman dipanggil berulang: kalau memang belum menyukai, tidak error.
func (r *LikeRepository) Delete(userID, activityID uint) error {
	return r.db.
		Where("user_id = ? AND activity_id = ?", userID, activityID).
		Delete(&model.Like{}).Error
}

func (r *LikeRepository) Count(activityID uint) (int64, error) {
	var n int64
	err := r.db.Model(&model.Like{}).Where("activity_id = ?", activityID).Count(&n).Error
	return n, err
}

type countRow struct {
	ActivityID uint
	N          int64
}

// Jumlah suka untuk banyak aktivitas sekaligus (satu query).
func (r *LikeRepository) CountByActivities(ids []uint) (map[uint]int64, error) {
	result := make(map[uint]int64, len(ids))
	if len(ids) == 0 {
		return result, nil
	}

	var rows []countRow
	err := r.db.Model(&model.Like{}).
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

// Dari daftar aktivitas, mana saja yang sudah disukai userID (satu query).
func (r *LikeRepository) LikedAmong(userID uint, ids []uint) (map[uint]bool, error) {
	set := make(map[uint]bool, len(ids))
	if len(ids) == 0 {
		return set, nil
	}

	var found []uint
	err := r.db.Model(&model.Like{}).
		Where("user_id = ? AND activity_id IN ?", userID, ids).
		Pluck("activity_id", &found).Error
	if err != nil {
		return nil, err
	}
	for _, id := range found {
		set[id] = true
	}
	return set, nil
}

// Daftar user yang menyukai sebuah aktivitas, yang terbaru dulu.
func (r *LikeRepository) ListLikers(activityID uint, limit, offset int) ([]model.User, error) {
	var users []model.User
	err := r.db.Model(&model.User{}).
		Select("users.*").
		Joins("JOIN likes ON likes.user_id = users.id").
		Where("likes.activity_id = ?", activityID).
		Order("likes.created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&users).Error
	return users, err
}
