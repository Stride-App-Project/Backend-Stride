package service

import (
	"errors"
	"io"
	"strings"

	"gorm.io/gorm"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/dto"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/repository"
)

const (
	maxPostImages  = 4
	maxCaptionLen  = 1000
	imageURLPrefix = "/media/"
)

var (
	ErrPostNotFound      = errors.New("post tidak ditemukan")
	ErrNoImages          = errors.New("post harus berisi minimal 1 gambar (field images)")
	ErrTooManyImages     = errors.New("satu post maksimal 4 gambar")
	ErrCaptionTooLong    = errors.New("keterangan maksimal 1000 karakter")
	ErrInvalidVisibility = errors.New("visibility harus public, followers, atau private")
)

type PostService struct {
	posts   *repository.PostRepository
	users   *repository.UserRepository
	follows *repository.FollowRepository
	images  *ImageService
}

func NewPostService(
	posts *repository.PostRepository,
	users *repository.UserRepository,
	follows *repository.FollowRepository,
	images *ImageService,
) *PostService {
	return &PostService{posts: posts, users: users, follows: follows, images: images}
}

// Create memproses semua gambar, lalu menyimpan post dan gambarnya.
// Kalau salah satu langkah gagal, gambar yang sudah tertulis di disk dihapus lagi.
func (s *PostService) Create(userID uint, caption, visibility string, files []io.Reader) (*dto.PostResponse, error) {
	if len(files) == 0 {
		return nil, ErrNoImages
	}
	if len(files) > maxPostImages {
		return nil, ErrTooManyImages
	}

	caption = strings.TrimSpace(caption)
	if len([]rune(caption)) > maxCaptionLen {
		return nil, ErrCaptionTooLong
	}

	visibility = strings.TrimSpace(visibility)
	if visibility == "" {
		visibility = model.VisibilityFollowers
	}
	if visibility != model.VisibilityPublic && visibility != model.VisibilityFollowers && visibility != model.VisibilityPrivate {
		return nil, ErrInvalidVisibility
	}

	stored := make([]*StoredImage, 0, len(files))
	cleanup := func() {
		for _, st := range stored {
			s.images.Delete(st.FileName)
		}
	}

	for _, f := range files {
		st, err := s.images.Process(f)
		if err != nil {
			cleanup()
			return nil, err
		}
		stored = append(stored, st)
	}

	post := &model.Post{UserID: userID, Caption: caption, Visibility: visibility}
	rows := make([]model.PostImage, 0, len(stored))
	for i, st := range stored {
		rows = append(rows, model.PostImage{
			FileName: st.FileName,
			Width:    st.Width,
			Height:   st.Height,
			Position: i,
		})
	}

	if err := s.posts.Create(post, rows); err != nil {
		cleanup()
		return nil, err
	}

	owner, err := s.users.FindByID(userID)
	if err != nil {
		return nil, err
	}
	res := toPostResponse(post, rows, owner)
	return &res, nil
}

// Get: pemilik selalu boleh melihat, user lain hanya kalau visibilitasnya mengizinkan.
// Kalau tidak boleh, balasannya sama dengan "tidak ada" supaya ID tidak bisa ditebak.
func (s *PostService) Get(viewerID, id uint) (*dto.PostResponse, error) {
	post, err := s.posts.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}

	canSee, err := canViewByVisibility(s.follows, viewerID, post.UserID, post.Visibility)
	if err != nil {
		return nil, err
	}
	if !canSee {
		return nil, ErrPostNotFound
	}

	owner, err := s.users.FindByID(post.UserID)
	if err != nil {
		return nil, err
	}
	images, err := s.posts.ImagesByPostIDs([]uint{post.ID})
	if err != nil {
		return nil, err
	}

	res := toPostResponse(post, images[post.ID], owner)
	return &res, nil
}

// UserPosts: daftar post seseorang yang boleh dilihat viewer (untuk halaman profil).
func (s *PostService) UserPosts(viewerID, ownerID uint, page, limit int) ([]dto.PostResponse, error) {
	owner, err := s.users.FindByID(ownerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	visibilities, err := visibilitiesFor(s.follows, viewerID, ownerID)
	if err != nil {
		return nil, err
	}

	posts, err := s.posts.ListVisibleByUser(ownerID, visibilities, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}

	ids := make([]uint, 0, len(posts))
	for _, p := range posts {
		ids = append(ids, p.ID)
	}
	images, err := s.posts.ImagesByPostIDs(ids)
	if err != nil {
		return nil, err
	}

	result := make([]dto.PostResponse, 0, len(posts))
	for i := range posts {
		result = append(result, toPostResponse(&posts[i], images[posts[i].ID], owner))
	}
	return result, nil
}

// Delete menghapus post milik sendiri beserta file gambarnya.
func (s *PostService) Delete(userID, id uint) error {
	post, err := s.posts.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPostNotFound
		}
		return err
	}
	if post.UserID != userID {
		return ErrPostNotFound
	}

	images, err := s.posts.ImagesByPostIDs([]uint{id})
	if err != nil {
		return err
	}

	affected, err := s.posts.DeleteByIDAndUser(id, userID)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrPostNotFound
	}

	// File dihapus setelah data di database berhasil dihapus.
	for _, img := range images[id] {
		s.images.Delete(img.FileName)
	}
	return nil
}

func toPostResponse(p *model.Post, images []model.PostImage, owner *model.User) dto.PostResponse {
	imgs := make([]dto.PostImageResponse, 0, len(images))
	for _, img := range images {
		imgs = append(imgs, dto.PostImageResponse{
			URL:    imageURLPrefix + img.FileName,
			Width:  img.Width,
			Height: img.Height,
		})
	}
	return dto.PostResponse{
		ID:         p.ID,
		Caption:    p.Caption,
		Visibility: p.Visibility,
		CreatedAt:  p.CreatedAt.UTC(),
		Images:     imgs,
		User: dto.ActivityOwner{
			ID:       owner.ID,
			Name:     owner.Name,
			PhotoURL: owner.PhotoURL,
		},
	}
}
