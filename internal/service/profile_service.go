package service

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/dto"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/repository"
)

var (
	ErrUserNotFound     = errors.New("user tidak ditemukan")
	ErrNoProfileChanges = errors.New("tidak ada yang diubah: kirim name, photo_url, weight_kg, atau weekly_target_km")
	ErrInvalidProfile   = errors.New("data profil tidak valid: nama minimal 2 karakter, photo_url harus diawali http:// atau https://")
)

type ProfileService struct {
	users      *repository.UserRepository
	activities *repository.ActivityRepository
}

func NewProfileService(users *repository.UserRepository, activities *repository.ActivityRepository) *ProfileService {
	return &ProfileService{users: users, activities: activities}
}

// Get mengembalikan profil beserta total jarak, durasi, dan jumlah aktivitas.
func (s *ProfileService) Get(userID uint) (*dto.ProfileResponse, error) {
	user, err := s.users.FindByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	totals, err := s.activities.TotalsByUser(userID)
	if err != nil {
		return nil, err
	}

	res := toProfileResponse(user, totals)
	return &res, nil
}

func (s *ProfileService) Update(userID uint, req dto.UpdateProfileRequest) (*dto.ProfileResponse, error) {
	if req.Name == nil && req.PhotoURL == nil && req.WeightKg == nil && req.WeeklyTargetKm == nil {
		return nil, ErrNoProfileChanges
	}

	user, err := s.users.FindByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if len(name) < 2 {
			return nil, ErrInvalidProfile
		}
		user.Name = name
	}
	if req.PhotoURL != nil {
		photo := strings.TrimSpace(*req.PhotoURL)
		if photo != "" && !strings.HasPrefix(photo, "http://") && !strings.HasPrefix(photo, "https://") {
			return nil, ErrInvalidProfile
		}
		user.PhotoURL = photo
	}
	if req.WeightKg != nil {
		user.WeightKg = *req.WeightKg
	}
	if req.WeeklyTargetKm != nil {
		user.WeeklyTargetKm = *req.WeeklyTargetKm
	}

	if err := s.users.UpdateProfile(user); err != nil {
		return nil, err
	}

	return s.Get(userID)
}

func toProfileResponse(u *model.User, t repository.ActivityTotals) dto.ProfileResponse {
	return dto.ProfileResponse{
		ID:             u.ID,
		Name:           u.Name,
		Email:          u.Email,
		PhotoURL:       u.PhotoURL,
		WeightKg:       u.WeightKg,
		WeeklyTargetKm: u.WeeklyTargetKm,
		Totals: dto.Totals{
			DistanceM:  t.TotalDistanceM,
			DurationS:  t.TotalDurationS,
			Activities: t.TotalActivities,
		},
	}
}
