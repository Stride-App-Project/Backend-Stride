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
	ErrCommentNotFound = errors.New("komentar tidak ditemukan")
	ErrEmptyComment    = errors.New("komentar tidak boleh kosong")
)

// EngagementService mengurus suka dan komentar.
// Aturan utama: kamu hanya bisa menyukai atau mengomentari aktivitas yang boleh kamu lihat.
type EngagementService struct {
	activities    *ActivityService
	activityRepo  *repository.ActivityRepository
	users         *repository.UserRepository
	follows       *repository.FollowRepository
	likes         *repository.LikeRepository
	comments      *repository.CommentRepository
	notifications *NotificationService
}

func NewEngagementService(
	activities *ActivityService,
	activityRepo *repository.ActivityRepository,
	users *repository.UserRepository,
	follows *repository.FollowRepository,
	likes *repository.LikeRepository,
	comments *repository.CommentRepository,
	notifications *NotificationService,
) *EngagementService {
	return &EngagementService{
		activities:    activities,
		activityRepo:  activityRepo,
		users:         users,
		follows:       follows,
		likes:         likes,
		comments:      comments,
		notifications: notifications,
	}
}

func (s *EngagementService) Like(viewerID, activityID uint) (*dto.LikeState, error) {
	a, err := s.activities.FindVisible(viewerID, activityID)
	if err != nil {
		return nil, err
	}

	created, err := s.likes.Create(viewerID, activityID)
	if err != nil {
		return nil, err
	}
	if created {
		s.notifications.Notify(a.UserID, viewerID, model.NotifLike, activityID, "")
	}
	return s.likeState(activityID, true)
}

func (s *EngagementService) Unlike(viewerID, activityID uint) (*dto.LikeState, error) {
	a, err := s.activities.FindVisible(viewerID, activityID)
	if err != nil {
		return nil, err
	}

	if err := s.likes.Delete(viewerID, activityID); err != nil {
		return nil, err
	}
	s.notifications.Retract(a.UserID, viewerID, model.NotifLike, activityID)
	return s.likeState(activityID, false)
}

func (s *EngagementService) likeState(activityID uint, liked bool) (*dto.LikeState, error) {
	count, err := s.likes.Count(activityID)
	if err != nil {
		return nil, err
	}
	return &dto.LikeState{Liked: liked, LikeCount: count}, nil
}

// Likers: daftar user yang menyukai aktivitas.
func (s *EngagementService) Likers(viewerID, activityID uint, page, limit int) ([]dto.UserSummary, error) {
	if _, err := s.activities.FindVisible(viewerID, activityID); err != nil {
		return nil, err
	}

	users, err := s.likes.ListLikers(activityID, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}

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

func (s *EngagementService) AddComment(viewerID, activityID uint, content string) (*dto.CommentResponse, error) {
	a, err := s.activities.FindVisible(viewerID, activityID)
	if err != nil {
		return nil, err
	}

	content = strings.TrimSpace(content)
	if content == "" {
		return nil, ErrEmptyComment
	}

	c := &model.Comment{ActivityID: activityID, UserID: viewerID, Content: content}
	if err := s.comments.Create(c); err != nil {
		return nil, err
	}
	s.notifications.Notify(a.UserID, viewerID, model.NotifComment, activityID, content)

	author, err := s.users.FindByID(viewerID)
	if err != nil {
		return nil, err
	}
	res := toCommentResponse(c, author)
	return &res, nil
}

// Comments: daftar komentar sebuah aktivitas, yang paling lama dulu.
func (s *EngagementService) Comments(viewerID, activityID uint, page, limit int) ([]dto.CommentResponse, error) {
	if _, err := s.activities.FindVisible(viewerID, activityID); err != nil {
		return nil, err
	}

	items, err := s.comments.ListByActivity(activityID, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}

	seen := make(map[uint]bool)
	ids := make([]uint, 0, len(items))
	for _, c := range items {
		if !seen[c.UserID] {
			seen[c.UserID] = true
			ids = append(ids, c.UserID)
		}
	}
	authors, err := s.users.FindByIDs(ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[uint]model.User, len(authors))
	for _, a := range authors {
		byID[a.ID] = a
	}

	result := make([]dto.CommentResponse, 0, len(items))
	for i := range items {
		author := byID[items[i].UserID]
		result = append(result, toCommentResponse(&items[i], &author))
	}
	return result, nil
}

// DeleteComment: boleh dilakukan oleh penulis komentar, atau pemilik aktivitasnya.
// Selain itu dibalas "tidak ditemukan".
func (s *EngagementService) DeleteComment(viewerID, commentID uint) error {
	c, err := s.comments.FindByID(commentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrCommentNotFound
		}
		return err
	}

	if c.UserID != viewerID {
		a, err := s.activityRepo.FindByID(c.ActivityID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrCommentNotFound
			}
			return err
		}
		if a.UserID != viewerID {
			return ErrCommentNotFound
		}
	}

	return s.comments.Delete(commentID)
}

func toCommentResponse(c *model.Comment, author *model.User) dto.CommentResponse {
	return dto.CommentResponse{
		ID:         c.ID,
		ActivityID: c.ActivityID,
		Content:    c.Content,
		CreatedAt:  c.CreatedAt.UTC(),
		User: dto.ActivityOwner{
			ID:       author.ID,
			Name:     author.Name,
			PhotoURL: author.PhotoURL,
		},
	}
}
