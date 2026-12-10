package repository

import (
	"gorm.io/gorm"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/util"
)

// Repository: hanya urusan database, tanpa aturan bisnis.
type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

// Kalau tidak ketemu, error-nya gorm.ErrRecordNotFound.
func (r *UserRepository) FindByEmail(email string) (*model.User, error) {
	var user model.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByID(id uint) (*model.User, error) {
	var user model.User
	if err := r.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// Ambil banyak user sekaligus dalam satu query.
func (r *UserRepository) FindByIDs(ids []uint) ([]model.User, error) {
	var users []model.User
	if len(ids) == 0 {
		return users, nil
	}
	err := r.db.Where("id IN ?", ids).Find(&users).Error
	return users, err
}

// Hanya kolom profil yang ditulis. Select dipakai supaya nilai 0 atau kosong tetap tersimpan
// dan kolom lain (email, password) tidak tersentuh.
func (r *UserRepository) UpdateProfile(user *model.User) error {
	return r.db.Model(user).Select("Name", "PhotoURL", "WeightKg", "WeeklyTargetKm").Updates(user).Error
}

// Cari user berdasarkan nama (tanpa peduli huruf besar/kecil), tidak termasuk user itu sendiri.
func (r *UserRepository) SearchByName(q string, excludeID uint, limit, offset int) ([]model.User, error) {
	var users []model.User
	err := r.db.
		Where("name ILIKE ? AND id <> ?", "%"+util.EscapeLike(q)+"%", excludeID).
		Order("name ASC").
		Limit(limit).
		Offset(offset).
		Find(&users).Error
	return users, err
}
