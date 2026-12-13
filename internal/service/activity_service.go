package service

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/dto"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/repository"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/util"
)

var (
	ErrInvalidActivity  = errors.New("jarak tidak valid: kirim rute (minimal 2 titik) atau distance_m lebih dari 0")
	ErrActivityNotFound = errors.New("aktivitas tidak ditemukan")
	ErrNothingToUpdate  = errors.New("tidak ada yang diubah: kirim title, type, atau visibility")
	ErrEmptyTitle       = errors.New("title tidak boleh kosong")
)

type ActivityService struct {
	activities *repository.ActivityRepository
	users      *repository.UserRepository
	follows    *repository.FollowRepository
	likes      *repository.LikeRepository
	comments   *repository.CommentRepository
}

func NewActivityService(
	activities *repository.ActivityRepository,
	users *repository.UserRepository,
	follows *repository.FollowRepository,
	likes *repository.LikeRepository,
	comments *repository.CommentRepository,
) *ActivityService {
	return &ActivityService{
		activities: activities,
		users:      users,
		follows:    follows,
		likes:      likes,
		comments:   comments,
	}
}

func (s *ActivityService) Create(userID uint, req dto.CreateActivityRequest) (*dto.ActivityResponse, error) {
	route := make(model.RoutePoints, 0, len(req.Route))
	for _, p := range req.Route {
		route = append(route, model.RoutePoint{Lat: p.Lat, Lng: p.Lng, T: p.T})
	}

	// Ada rute -> jarak dihitung server (Haversine). Tidak ada rute -> input manual.
	distance := req.DistanceM
	isManual := len(route) < 2
	if !isManual {
		distance = util.RouteDistanceM(route)
	}
	if distance <= 0 {
		return nil, ErrInvalidActivity
	}

	visibility := req.Visibility
	if visibility == "" {
		visibility = model.VisibilityFollowers
	}

	a := &model.Activity{
		UserID:        userID,
		Title:         req.Title,
		Type:          req.Type,
		DistanceM:     distance,
		DurationS:     req.DurationS,
		AvgPaceSPerKm: util.PaceSecPerKm(distance, req.DurationS),
		StartedAt:     req.StartedAt.UTC(),
		Route:         route,
		IsManual:      isManual,
		Visibility:    visibility,
	}
	if err := s.activities.Create(a); err != nil {
		return nil, err
	}

	res := toActivityResponse(a, true)
	// Aktivitas sudah tersimpan. Kalau berat badan gagal dibaca, kalori dilewati saja
	// dan tidak membuat penyimpanan dianggap gagal (supaya klien tidak mengirim ulang).
	if weight, err := s.weightOf(userID); err == nil {
		setCalories(&res, a, weight)
	}
	return &res, nil
}

// List = riwayat milik sendiri (semua visibilitas), lengkap dengan estimasi kalori.
func (s *ActivityService) List(userID uint, page, limit int) ([]dto.ActivityResponse, error) {
	items, err := s.activities.ListByUser(userID, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}

	weight, err := s.weightOf(userID)
	if err != nil {
		return nil, err
	}

	result := make([]dto.ActivityResponse, 0, len(items))
	for i := range items {
		res := toActivityResponse(&items[i], false)
		setCalories(&res, &items[i], weight)
		result = append(result, res)
	}
	return result, nil
}

// FindVisible mengembalikan aktivitas kalau viewer boleh melihatnya:
// pemilik selalu boleh, user lain hanya kalau visibilitasnya mengizinkan.
// Kalau tidak boleh, balasannya sama dengan "tidak ada" supaya ID tidak bisa ditebak.
func (s *ActivityService) FindVisible(viewerID, id uint) (*model.Activity, error) {
	a, err := s.activities.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrActivityNotFound
		}
		return nil, err
	}

	if a.UserID == viewerID {
		return a, nil
	}

	canSee, err := s.canView(viewerID, a)
	if err != nil {
		return nil, err
	}
	if !canSee {
		return nil, ErrActivityNotFound
	}
	return a, nil
}

// GetByID: detail aktivitas beserta pemilik, jumlah suka, dan jumlah komentar.
// Estimasi kalori hanya disertakan kalau viewer adalah pemiliknya.
func (s *ActivityService) GetByID(viewerID, id uint) (*dto.FeedItem, error) {
	a, err := s.FindVisible(viewerID, id)
	if err != nil {
		return nil, err
	}

	owner, err := s.users.FindByID(a.UserID)
	if err != nil {
		return nil, err
	}

	items := []dto.FeedItem{toFeedItem(a, owner, true)}
	if a.UserID == viewerID {
		setCalories(&items[0].ActivityResponse, a, owner.WeightKg)
	}
	if err := s.addEngagement(viewerID, items); err != nil {
		return nil, err
	}
	return &items[0], nil
}

// Feed: aktivitas sendiri + aktivitas orang yang diikuti (public dan followers).
func (s *ActivityService) Feed(viewerID uint, page, limit int) ([]dto.FeedItem, error) {
	items, err := s.activities.FeedForUser(viewerID, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}
	return s.withOwners(viewerID, items)
}

// UserActivities: daftar aktivitas seseorang yang boleh dilihat viewer.
func (s *ActivityService) UserActivities(viewerID, ownerID uint, page, limit int) ([]dto.FeedItem, error) {
	if _, err := s.users.FindByID(ownerID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	visibilities, err := s.allowedVisibilities(viewerID, ownerID)
	if err != nil {
		return nil, err
	}

	items, err := s.activities.ListVisibleByUser(ownerID, visibilities, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}
	return s.withOwners(viewerID, items)
}

// Update mengubah nama, jenis, dan/atau visibilitas aktivitas milik user.
func (s *ActivityService) Update(userID, id uint, req dto.UpdateActivityRequest) (*dto.ActivityResponse, error) {
	if req.Title == nil && req.Type == nil && req.Visibility == nil {
		return nil, ErrNothingToUpdate
	}

	a, err := s.activities.FindByIDAndUser(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrActivityNotFound
		}
		return nil, err
	}

	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			return nil, ErrEmptyTitle
		}
		a.Title = title
	}
	if req.Type != nil {
		a.Type = *req.Type
	}
	if req.Visibility != nil {
		a.Visibility = *req.Visibility
	}

	if err := s.activities.UpdateEditable(a); err != nil {
		return nil, err
	}

	res := toActivityResponse(a, false)
	// Mengganti jenis aktivitas mengubah faktor kalori, jadi dihitung ulang.
	if weight, err := s.weightOf(userID); err == nil {
		setCalories(&res, a, weight)
	}
	return &res, nil
}

// Delete menghapus aktivitas milik user (beserta suka, komentar, dan notifikasinya).
func (s *ActivityService) Delete(userID, id uint) error {
	affected, err := s.activities.DeleteByIDAndUser(id, userID)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrActivityNotFound
	}
	return nil
}

// weightOf membaca berat badan user (0 = belum diisi).
func (s *ActivityService) weightOf(userID uint) (float64, error) {
	user, err := s.users.FindByID(userID)
	if err != nil {
		return 0, err
	}
	return user.WeightKg, nil
}

// canView: apakah viewer (yang bukan pemilik) boleh melihat aktivitas ini.
func (s *ActivityService) canView(viewerID uint, a *model.Activity) (bool, error) {
	switch a.Visibility {
	case model.VisibilityPublic:
		return true, nil
	case model.VisibilityFollowers:
		return s.follows.IsFollowing(viewerID, a.UserID)
	default: // private
		return false, nil
	}
}

// allowedVisibilities: visibilitas apa saja milik ownerID yang boleh dilihat viewerID.
func (s *ActivityService) allowedVisibilities(viewerID, ownerID uint) ([]string, error) {
	if viewerID == ownerID {
		return []string{model.VisibilityPublic, model.VisibilityFollowers, model.VisibilityPrivate}, nil
	}

	following, err := s.follows.IsFollowing(viewerID, ownerID)
	if err != nil {
		return nil, err
	}
	if following {
		return []string{model.VisibilityPublic, model.VisibilityFollowers}, nil
	}
	return []string{model.VisibilityPublic}, nil
}

// withOwners melengkapi daftar aktivitas dengan data pemilik, jumlah suka, dan jumlah komentar.
// Semuanya diambil dengan satu query per jenis data, bukan satu query per aktivitas.
// Estimasi kalori hanya diisi untuk aktivitas milik viewer sendiri.
func (s *ActivityService) withOwners(viewerID uint, items []model.Activity) ([]dto.FeedItem, error) {
	seen := make(map[uint]bool)
	ids := make([]uint, 0, len(items))
	for _, a := range items {
		if !seen[a.UserID] {
			seen[a.UserID] = true
			ids = append(ids, a.UserID)
		}
	}

	owners, err := s.users.FindByIDs(ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[uint]model.User, len(owners))
	for _, o := range owners {
		byID[o.ID] = o
	}

	// Kalau viewer punya aktivitas di daftar ini, berat badannya sudah ada di byID.
	viewerWeight := byID[viewerID].WeightKg

	result := make([]dto.FeedItem, 0, len(items))
	for i := range items {
		owner := byID[items[i].UserID]
		item := toFeedItem(&items[i], &owner, false)
		if items[i].UserID == viewerID {
			setCalories(&item.ActivityResponse, &items[i], viewerWeight)
		}
		result = append(result, item)
	}

	if err := s.addEngagement(viewerID, result); err != nil {
		return nil, err
	}
	return result, nil
}

// addEngagement mengisi like_count, comment_count, dan liked_by_me untuk semua item.
func (s *ActivityService) addEngagement(viewerID uint, items []dto.FeedItem) error {
	if len(items) == 0 {
		return nil
	}

	ids := make([]uint, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.ID)
	}

	likeCounts, err := s.likes.CountByActivities(ids)
	if err != nil {
		return err
	}
	commentCounts, err := s.comments.CountByActivities(ids)
	if err != nil {
		return err
	}
	liked, err := s.likes.LikedAmong(viewerID, ids)
	if err != nil {
		return err
	}

	for i := range items {
		id := items[i].ID
		items[i].LikeCount = likeCounts[id]
		items[i].CommentCount = commentCounts[id]
		items[i].LikedByMe = liked[id]
	}
	return nil
}

// setCalories mengisi estimasi kalori kalau berat badan sudah diisi (weightKg > 0).
func setCalories(res *dto.ActivityResponse, a *model.Activity, weightKg float64) {
	if weightKg <= 0 {
		return
	}
	kcal := util.RoundKcal(util.EstimateCalories(weightKg, a.DistanceM, a.Type))
	res.Calories = &kcal
}

func toFeedItem(a *model.Activity, owner *model.User, withRoute bool) dto.FeedItem {
	return dto.FeedItem{
		ActivityResponse: toActivityResponse(a, withRoute),
		User: dto.ActivityOwner{
			ID:       owner.ID,
			Name:     owner.Name,
			PhotoURL: owner.PhotoURL,
		},
	}
}

func toActivityResponse(a *model.Activity, withRoute bool) dto.ActivityResponse {
	res := dto.ActivityResponse{
		ID:            a.ID,
		Title:         a.Title,
		Type:          a.Type,
		DistanceM:     a.DistanceM,
		DurationS:     a.DurationS,
		AvgPaceSPerKm: a.AvgPaceSPerKm,
		StartedAt:     a.StartedAt.UTC(),
		IsManual:      a.IsManual,
		Visibility:    a.Visibility,
	}
	if withRoute {
		res.Route = make([]dto.RoutePoint, 0, len(a.Route))
		for _, p := range a.Route {
			res.Route = append(res.Route, dto.RoutePoint{Lat: p.Lat, Lng: p.Lng, T: p.T})
		}
	}
	return res
}
