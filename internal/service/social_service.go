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
	ErrCannotFollowSelf = errors.New("tidak bisa mengikuti diri sendiri")
	ErrQueryTooShort    = errors.New("kata pencarian minimal 2 karakter")
	// ErrUserNotFound sudah didefinisikan di profile_service.go
)

type SocialService struct {
	users         *repository.UserRepository
	follows       *repository.FollowRepository
	notifications *NotificationService
}

func NewSocialService(
	users *repository.UserRepository,
	follows *repository.FollowRepository,
	notifications *NotificationService,
) *SocialService {
	return &SocialService{users: users, follows: follows, notifications: notifications}
}

func (s *SocialService) Follow(userID, targetID uint) error {
	if userID == targetID {
		return ErrCannotFollowSelf
	}
	if _, err := s.findUser(targetID); err != nil {
		return err
	}

	created, err := s.follows.Create(userID, targetID)
	if err != nil {
		return err
	}
	if created {
		s.notifications.Notify(targetID, userID, model.NotifFollow, 0, "")
	}
	return nil
}

func (s *SocialService) Unfollow(userID, targetID uint) error {
	if err := s.follows.Delete(userID, targetID); err != nil {
		return err
	}
	s.notifications.Retract(targetID, userID, model.NotifFollow, 0)
	return nil
}

// Profile = profil publik seseorang, dilihat oleh viewerID.
func (s *SocialService) Profile(viewerID, targetID uint) (*dto.PublicProfile, error) {
	user, err := s.findUser(targetID)
	if err != nil {
		return nil, err
	}

	followers, err := s.follows.CountFollowers(targetID)
	if err != nil {
		return nil, err
	}
	following, err := s.follows.CountFollowing(targetID)
	if err != nil {
		return nil, err
	}

	isSelf := viewerID == targetID
	isFollowing := false
	if !isSelf {
		isFollowing, err = s.follows.IsFollowing(viewerID, targetID)
		if err != nil {
			return nil, err
		}
	}

	return &dto.PublicProfile{
		ID:             user.ID,
		Name:           user.Name,
		PhotoURL:       user.PhotoURL,
		FollowersCount: followers,
		FollowingCount: following,
		IsFollowing:    isFollowing,
		IsSelf:         isSelf,
	}, nil
}

func (s *SocialService) Search(viewerID uint, q string, page, limit int) ([]dto.UserSummary, error) {
	q = strings.TrimSpace(q)
	if len([]rune(q)) < 2 {
		return nil, ErrQueryTooShort
	}

	users, err := s.users.SearchByName(q, viewerID, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}
	return s.toSummaries(viewerID, users)
}

func (s *SocialService) Followers(viewerID, userID uint, page, limit int) ([]dto.UserSummary, error) {
	if _, err := s.findUser(userID); err != nil {
		return nil, err
	}
	users, err := s.follows.ListFollowers(userID, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}
	return s.toSummaries(viewerID, users)
}

func (s *SocialService) Following(viewerID, userID uint, page, limit int) ([]dto.UserSummary, error) {
	if _, err := s.findUser(userID); err != nil {
		return nil, err
	}
	users, err := s.follows.ListFollowing(userID, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}
	return s.toSummaries(viewerID, users)
}

func (s *SocialService) findUser(id uint) (*model.User, error) {
	user, err := s.users.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

// Mengubah daftar user jadi ringkasan, sekaligus menandai siapa saja yang diikuti viewer.
func (s *SocialService) toSummaries(viewerID uint, users []model.User) ([]dto.UserSummary, error) {
	ids := make([]uint, 0, len(users))
	for _, u := range users {
		ids = append(ids, u.ID)
	}

	followed, err := s.follows.FollowedAmong(viewerID, ids)
	if err != nil {
		return nil, err
	}

	result := make([]dto.UserSummary, 0, len(users))
	for _, u := range users {
		result = append(result, dto.UserSummary{
			ID:          u.ID,
			Name:        u.Name,
			PhotoURL:    u.PhotoURL,
			IsFollowing: followed[u.ID],
		})
	}
	return result, nil
}
