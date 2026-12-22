package service

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/dto"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/repository"
)

// PostEngagementService mengurus suka dan komentar untuk post foto.
// Aturannya sama dengan aktivitas: hanya bisa menyukai atau mengomentari post yang boleh dilihat.
// (ErrCommentNotFound dan ErrEmptyComment dipakai bersama, didefinisikan di engagement_service.go.)
type PostEngagementService struct {
	posts         *PostService
	postRepo      *repository.PostRepository
	users         *repository.UserRepository
	follows       *repository.FollowRepository
	likes         *repository.PostLikeRepository
	comments      *repository.PostCommentRepository
	notifications *NotificationService
}

func NewPostEngagementService(
	posts *PostService,
	postRepo *repository.PostRepository,
	users *repository.UserRepository,
	follows *repository.FollowRepository,
	likes *repository.PostLikeRepository,
	comments *repository.PostCommentRepository,
	notifications *NotificationService,
) *PostEngagementService {
	return &PostEngagementService{
		posts:         posts,
		postRepo:      postRepo,
		users:         users,
		follows:       follows,
		likes:         likes,
		comments:      comments,
		notifications: notifications,
	}
}

func (s *PostEngagementService) Like(viewerID, postID uint) (*dto.LikeState, error) {
	p, err := s.posts.FindVisible(viewerID, postID)
	if err != nil {
		return nil, err
	}

	created, err := s.likes.Create(viewerID, postID)
	if err != nil {
		return nil, err
	}
	if created {
		s.notifications.NotifyPost(p.UserID, viewerID, model.NotifLike, postID, "")
	}
	return s.likeState(postID, true)
}

func (s *PostEngagementService) Unlike(viewerID, postID uint) (*dto.LikeState, error) {
	p, err := s.posts.FindVisible(viewerID, postID)
	if err != nil {
		return nil, err
	}

	if err := s.likes.Delete(viewerID, postID); err != nil {
		return nil, err
	}
	s.notifications.RetractPost(p.UserID, viewerID, model.NotifLike, postID)
	return s.likeState(postID, false)
}

func (s *PostEngagementService) likeState(postID uint, liked bool) (*dto.LikeState, error) {
	count, err := s.likes.Count(postID)
	if err != nil {
		return nil, err
	}
	return &dto.LikeState{Liked: liked, LikeCount: count}, nil
}

// Likers: daftar user yang menyukai post.
func (s *PostEngagementService) Likers(viewerID, postID uint, page, limit int) ([]dto.UserSummary, error) {
	if _, err := s.posts.FindVisible(viewerID, postID); err != nil {
		return nil, err
	}

	users, err := s.likes.ListLikers(postID, limit, (page-1)*limit)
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

func (s *PostEngagementService) AddComment(viewerID, postID uint, content string) (*dto.PostCommentResponse, error) {
	p, err := s.posts.FindVisible(viewerID, postID)
	if err != nil {
		return nil, err
	}

	content = strings.TrimSpace(content)
	if content == "" {
		return nil, ErrEmptyComment
	}

	c := &model.PostComment{PostID: postID, UserID: viewerID, Content: content}
	if err := s.comments.Create(c); err != nil {
		return nil, err
	}
	s.notifications.NotifyPost(p.UserID, viewerID, model.NotifComment, postID, content)

	author, err := s.users.FindByID(viewerID)
	if err != nil {
		return nil, err
	}
	res := toPostCommentResponse(c, author)
	return &res, nil
}

// Comments: daftar komentar sebuah post, yang paling lama dulu.
func (s *PostEngagementService) Comments(viewerID, postID uint, page, limit int) ([]dto.PostCommentResponse, error) {
	if _, err := s.posts.FindVisible(viewerID, postID); err != nil {
		return nil, err
	}

	items, err := s.comments.ListByPost(postID, limit, (page-1)*limit)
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

	result := make([]dto.PostCommentResponse, 0, len(items))
	for i := range items {
		author := byID[items[i].UserID]
		result = append(result, toPostCommentResponse(&items[i], &author))
	}
	return result, nil
}

// DeleteComment: boleh dilakukan oleh penulis komentar, atau pemilik post.
// Komentar harus memang milik post yang disebut di alamat. Selain itu dibalas "tidak ditemukan".
func (s *PostEngagementService) DeleteComment(viewerID, postID, commentID uint) error {
	c, err := s.comments.FindByID(commentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrCommentNotFound
		}
		return err
	}
	if c.PostID != postID {
		return ErrCommentNotFound
	}

	if c.UserID != viewerID {
		p, err := s.postRepo.FindByID(postID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrCommentNotFound
			}
			return err
		}
		if p.UserID != viewerID {
			return ErrCommentNotFound
		}
	}

	return s.comments.Delete(commentID)
}

func toPostCommentResponse(c *model.PostComment, author *model.User) dto.PostCommentResponse {
	return dto.PostCommentResponse{
		ID:        c.ID,
		PostID:    c.PostID,
		Content:   c.Content,
		CreatedAt: c.CreatedAt.UTC(),
		User: dto.ActivityOwner{
			ID:       author.ID,
			Name:     author.Name,
			PhotoURL: author.PhotoURL,
		},
	}
}
