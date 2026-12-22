package repository

import (
	"gorm.io/gorm"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
)

type PostCommentRepository struct {
	db *gorm.DB
}

func NewPostCommentRepository(db *gorm.DB) *PostCommentRepository {
	return &PostCommentRepository{db: db}
}

func (r *PostCommentRepository) Create(c *model.PostComment) error {
	return r.db.Create(c).Error
}

func (r *PostCommentRepository) FindByID(id uint) (*model.PostComment, error) {
	var c model.PostComment
	if err := r.db.First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *PostCommentRepository) Delete(id uint) error {
	return r.db.Delete(&model.PostComment{}, id).Error
}

// Komentar sebuah post, yang paling lama dulu (urutan percakapan).
func (r *PostCommentRepository) ListByPost(postID uint, limit, offset int) ([]model.PostComment, error) {
	var items []model.PostComment
	err := r.db.
		Where("post_id = ?", postID).
		Order("created_at ASC, id ASC").
		Limit(limit).
		Offset(offset).
		Find(&items).Error
	return items, err
}

// Jumlah komentar untuk banyak post sekaligus (satu query).
func (r *PostCommentRepository) CountByPosts(ids []uint) (map[uint]int64, error) {
	result := make(map[uint]int64, len(ids))
	if len(ids) == 0 {
		return result, nil
	}

	var rows []postCountRow
	err := r.db.Model(&model.PostComment{}).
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
