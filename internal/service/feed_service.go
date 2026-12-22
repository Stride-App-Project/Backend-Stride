package service

import (
	"errors"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/dto"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/repository"
)

var ErrInvalidKind = errors.New("kind harus activity atau post")

// FeedService menggabungkan aktivitas dan post dalam satu feed.
type FeedService struct {
	feed       *repository.FeedRepository
	postRepo   *repository.PostRepository
	users      *repository.UserRepository
	activities *ActivityService
	posts      *PostService
}

func NewFeedService(
	feed *repository.FeedRepository,
	postRepo *repository.PostRepository,
	users *repository.UserRepository,
	activities *ActivityService,
	posts *PostService,
) *FeedService {
	return &FeedService{feed: feed, postRepo: postRepo, users: users, activities: activities, posts: posts}
}

// Feed mengembalikan satu halaman item campuran, terbaru dulu. Tiap item punya field "kind":
// dto.FeedActivity untuk aktivitas dan dto.FeedPost untuk post.
// kind boleh kosong (semua), "activity", atau "post".
func (s *FeedService) Feed(viewerID uint, kind string, page, limit int) ([]interface{}, error) {
	if kind != "" && kind != "activity" && kind != "post" {
		return nil, ErrInvalidKind
	}

	refs, err := s.feed.Refs(viewerID, kind, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}

	var activityIDs, postIDs []uint
	for _, ref := range refs {
		switch ref.Kind {
		case "activity":
			activityIDs = append(activityIDs, ref.ID)
		case "post":
			postIDs = append(postIDs, ref.ID)
		}
	}

	// Aktivitas: memakai pembuat item yang sama dengan feed lama (pemilik, suka, komentar, kalori).
	activityItems := make(map[uint]dto.FeedActivity, len(activityIDs))
	if len(activityIDs) > 0 {
		acts, err := s.feed.ActivitiesByIDs(activityIDs)
		if err != nil {
			return nil, err
		}
		items, err := s.activities.withOwners(viewerID, acts)
		if err != nil {
			return nil, err
		}
		for _, it := range items {
			activityItems[it.ID] = dto.FeedActivity{Kind: "activity", FeedItem: it}
		}
	}

	// Post: gambar, pemilik, dan jumlah suka/komentar masing-masing satu query untuk seluruh halaman.
	postItems := make(map[uint]dto.FeedPost, len(postIDs))
	if len(postIDs) > 0 {
		posts, err := s.feed.PostsByIDs(postIDs)
		if err != nil {
			return nil, err
		}
		images, err := s.postRepo.ImagesByPostIDs(postIDs)
		if err != nil {
			return nil, err
		}

		seen := make(map[uint]bool)
		ownerIDs := make([]uint, 0, len(posts))
		for _, p := range posts {
			if !seen[p.UserID] {
				seen[p.UserID] = true
				ownerIDs = append(ownerIDs, p.UserID)
			}
		}
		owners, err := s.users.FindByIDs(ownerIDs)
		if err != nil {
			return nil, err
		}
		ownerByID := make(map[uint]model.User, len(owners))
		for _, o := range owners {
			ownerByID[o.ID] = o
		}

		responses := make([]dto.PostResponse, 0, len(posts))
		for i := range posts {
			owner := ownerByID[posts[i].UserID]
			responses = append(responses, toPostResponse(&posts[i], images[posts[i].ID], &owner))
		}
		if err := s.posts.addEngagement(viewerID, responses); err != nil {
			return nil, err
		}
		for _, r := range responses {
			postItems[r.ID] = dto.FeedPost{Kind: "post", PostResponse: r}
		}
	}

	// Susun sesuai urutan feed. Item yang sudah terhapus di antara dua query dilewati.
	result := make([]interface{}, 0, len(refs))
	for _, ref := range refs {
		switch ref.Kind {
		case "activity":
			if it, ok := activityItems[ref.ID]; ok {
				result = append(result, it)
			}
		case "post":
			if it, ok := postItems[ref.ID]; ok {
				result = append(result, it)
			}
		}
	}
	return result, nil
}
