package repository

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
)

type FollowRepository struct {
	db *gorm.DB
}

func NewFollowRepository(db *gorm.DB) *FollowRepository {
	return &FollowRepository{db: db}
}

// Create aman dipanggil berulang: kalau sudah mengikuti, tidak error dan tidak dobel.
// Mengembalikan true kalau barisnya benar-benar baru dibuat.
func (r *FollowRepository) Create(followerID, followeeID uint) (bool, error) {
	f := &model.Follow{FollowerID: followerID, FolloweeID: followeeID}
	res := r.db.Clauses(clause.OnConflict{DoNothing: true}).Create(f)
	return res.RowsAffected > 0, res.Error
}

// Delete aman dipanggil berulang: kalau memang tidak mengikuti, tidak error.
func (r *FollowRepository) Delete(followerID, followeeID uint) error {
	return r.db.
		Where("follower_id = ? AND followee_id = ?", followerID, followeeID).
		Delete(&model.Follow{}).Error
}

func (r *FollowRepository) IsFollowing(followerID, followeeID uint) (bool, error) {
	var n int64
	err := r.db.Model(&model.Follow{}).
		Where("follower_id = ? AND followee_id = ?", followerID, followeeID).
		Count(&n).Error
	return n > 0, err
}

// Jumlah orang yang mengikuti userID.
func (r *FollowRepository) CountFollowers(userID uint) (int64, error) {
	var n int64
	err := r.db.Model(&model.Follow{}).Where("followee_id = ?", userID).Count(&n).Error
	return n, err
}

// Jumlah orang yang diikuti userID.
func (r *FollowRepository) CountFollowing(userID uint) (int64, error) {
	var n int64
	err := r.db.Model(&model.Follow{}).Where("follower_id = ?", userID).Count(&n).Error
	return n, err
}

// Daftar pengikut userID, yang terbaru dulu.
func (r *FollowRepository) ListFollowers(userID uint, limit, offset int) ([]model.User, error) {
	var users []model.User
	err := r.db.Model(&model.User{}).
		Select("users.*").
		Joins("JOIN follows ON follows.follower_id = users.id").
		Where("follows.followee_id = ?", userID).
		Order("follows.created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&users).Error
	return users, err
}

// Daftar orang yang diikuti userID, yang terbaru dulu.
func (r *FollowRepository) ListFollowing(userID uint, limit, offset int) ([]model.User, error) {
	var users []model.User
	err := r.db.Model(&model.User{}).
		Select("users.*").
		Joins("JOIN follows ON follows.followee_id = users.id").
		Where("follows.follower_id = ?", userID).
		Order("follows.created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&users).Error
	return users, err
}

// Dari daftar id, mana saja yang diikuti followerID. Satu query untuk semuanya.
func (r *FollowRepository) FollowedAmong(followerID uint, ids []uint) (map[uint]bool, error) {
	set := make(map[uint]bool, len(ids))
	if len(ids) == 0 {
		return set, nil
	}

	var found []uint
	err := r.db.Model(&model.Follow{}).
		Where("follower_id = ? AND followee_id IN ?", followerID, ids).
		Pluck("followee_id", &found).Error
	if err != nil {
		return nil, err
	}
	for _, id := range found {
		set[id] = true
	}
	return set, nil
}
