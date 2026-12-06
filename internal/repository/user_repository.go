package repository

import (
	"gorm.io/gorm"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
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

// Hanya kolom profil yang ditulis. Select dipakai supaya nilai 0 atau kosong tetap tersimpan
// dan kolom lain (email, password) tidak tersentuh.
func (r *UserRepository) UpdateProfile(user *model.User) error {
	return r.db.Model(user).Select("Name", "PhotoURL", "WeightKg", "WeeklyTargetKm").Updates(user).Error
}
