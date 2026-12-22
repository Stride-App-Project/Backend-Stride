package repository

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
)

type PostLikeRepository struct {
	db *gorm.DB
}

func NewPostLikeRepository(db *gorm.DB) *PostLikeRepository {
	return &PostLikeRepository{db: db}
}

// Create aman dipanggil berulang. Mengembalikan true kalau barisnya benar-benar baru dibuat.
func (r *PostLikeRepository) Create(userID, postID uint) (bool, error) {
	l := &model.PostLike{UserID: userID, PostID: postID}
	res := r.db.Clauses(clause.OnConflict{DoNothing: true}).Create(l)
	return res.RowsAffected > 0, res.Error
}

func (r *PostLikeRepository) Delete(userID, postID uint) error {
	return r.db.Where("user_id = ? AND post_id = ?", userID, postID).Delete(&model.PostLike{}).Error
}

func (r *PostLikeRepository) Count(postID uint) (int64, error) {
	var n int64
	err := r.db.Model(&model.PostLike{}).Where("post_id = ?", postID).Count(&n).Error
	return n, err
}

type postCountRow struct {
	PostID uint
	N      int64
}

// Jumlah suka untuk banyak post sekaligus (satu query).
func (r *PostLikeRepository) CountByPosts(ids []uint) (map[uint]int64, error) {
	result := make(map[uint]int64, len(ids))
	if len(ids) == 0 {
		return result, nil
	}

	var rows []postCountRow
	err := r.db.Model(&model.PostLike{}).
		Select("post_id, COUNT(*) AS n").
		Where("post_id IN ?", ids).
		Group("post_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.PostID] = row.N
	}
	return result, nil
}

// Dari daftar post, mana saja yang sudah disukai userID (satu query).
func (r *PostLikeRepository) LikedAmong(userID uint, ids []uint) (map[uint]bool, error) {
	set := make(map[uint]bool, len(ids))
	if len(ids) == 0 {
		return set, nil
	}

	var found []uint
	err := r.db.Model(&model.PostLike{}).
		Where("user_id = ? AND post_id IN ?", userID, ids).
		Pluck("post_id", &found).Error
	if err != nil {
		return nil, err
	}
	for _, id := range found {
		set[id] = true
	}
	return set, nil
}

// Daftar user yang menyukai sebuah post, yang terbaru dulu.
func (r *PostLikeRepository) ListLikers(postID uint, limit, offset int) ([]model.User, error) {
	var users []model.User
	err := r.db.Model(&model.User{}).
		Select("users.*").
		Joins("JOIN post_likes ON post_likes.user_id = users.id").
		Where("post_likes.post_id = ?", postID).
		Order("post_likes.created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&users).Error
	return users, err
}
