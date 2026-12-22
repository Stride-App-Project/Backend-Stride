package repository

import (
	"gorm.io/gorm"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
)

type PostRepository struct {
	db *gorm.DB
}

func NewPostRepository(db *gorm.DB) *PostRepository {
	return &PostRepository{db: db}
}

// Create menyimpan post beserta gambarnya dalam satu transaksi.
func (r *PostRepository) Create(post *model.Post, images []model.PostImage) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(post).Error; err != nil {
			return err
		}
		for i := range images {
			images[i].PostID = post.ID
		}
		return tx.Create(&images).Error
	})
}

func (r *PostRepository) FindByID(id uint) (*model.Post, error) {
	var p model.Post
	if err := r.db.First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

// Gambar untuk banyak post sekaligus (satu query), terurut sesuai posisinya.
func (r *PostRepository) ImagesByPostIDs(ids []uint) (map[uint][]model.PostImage, error) {
	result := make(map[uint][]model.PostImage, len(ids))
	if len(ids) == 0 {
		return result, nil
	}

	var rows []model.PostImage
	err := r.db.Where("post_id IN ?", ids).Order("post_id ASC, position ASC").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.PostID] = append(result[row.PostID], row)
	}
	return result, nil
}

// Post milik ownerID yang visibilitasnya termasuk daftar visibilities, terbaru dulu.
func (r *PostRepository) ListVisibleByUser(ownerID uint, visibilities []string, limit, offset int) ([]model.Post, error) {
	var items []model.Post
	err := r.db.
		Where("user_id = ? AND visibility IN ?", ownerID, visibilities).
		Order("created_at DESC, id DESC").
		Limit(limit).
		Offset(offset).
		Find(&items).Error
	return items, err
}

// Menghapus post milik user beserta data gambar, suka, komentar, dan notifikasinya, dalam satu transaksi.
// Mengembalikan jumlah post yang terhapus (0 berarti tidak ada atau bukan milik user).
// File gambar di disk dihapus oleh service setelah transaksi ini berhasil.
func (r *PostRepository) DeleteByIDAndUser(id, userID uint) (int64, error) {
	var affected int64
	err := r.db.Transaction(func(tx *gorm.DB) error {
		res := tx.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Post{})
		if res.Error != nil {
			return res.Error
		}
		affected = res.RowsAffected
		if affected == 0 {
			return nil
		}
		if err := tx.Where("post_id = ?", id).Delete(&model.PostImage{}).Error; err != nil {
			return err
		}
		if err := tx.Where("post_id = ?", id).Delete(&model.PostLike{}).Error; err != nil {
			return err
		}
		if err := tx.Where("post_id = ?", id).Delete(&model.PostComment{}).Error; err != nil {
			return err
		}
		return tx.Where("post_id = ?", id).Delete(&model.Notification{}).Error
	})
	return affected, err
}

// Nama file gambar pertama (posisi 0) untuk banyak post sekaligus, dipakai sebagai thumbnail notifikasi.
func (r *PostRepository) FirstImageNames(ids []uint) (map[uint]string, error) {
	result := make(map[uint]string, len(ids))
	if len(ids) == 0 {
		return result, nil
	}

	var rows []model.PostImage
	err := r.db.Where("post_id IN ? AND position = 0", ids).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.PostID] = row.FileName
	}
	return result, nil
}
