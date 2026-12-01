package service

import (
	"errors"

	"gorm.io/gorm"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/dto"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/repository"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/util"
)

var (
	ErrInvalidActivity  = errors.New("jarak tidak valid: kirim rute (minimal 2 titik) atau distance_m lebih dari 0")
	ErrActivityNotFound = errors.New("aktivitas tidak ditemukan")
)

type ActivityService struct {
	activities *repository.ActivityRepository
}

func NewActivityService(activities *repository.ActivityRepository) *ActivityService {
	return &ActivityService{activities: activities}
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
	}
	if err := s.activities.Create(a); err != nil {
		return nil, err
	}

	res := toActivityResponse(a, true)
	return &res, nil
}

func (s *ActivityService) List(userID uint, page, limit int) ([]dto.ActivityResponse, error) {
	items, err := s.activities.ListByUser(userID, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}

	result := make([]dto.ActivityResponse, 0, len(items))
	for i := range items {
		result = append(result, toActivityResponse(&items[i], false))
	}
	return result, nil
}

func (s *ActivityService) GetByID(userID, id uint) (*dto.ActivityResponse, error) {
	a, err := s.activities.FindByIDAndUser(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrActivityNotFound
		}
		return nil, err
	}
	res := toActivityResponse(a, true)
	return &res, nil
}

func toActivityResponse(a *model.Activity, withRoute bool) dto.ActivityResponse {
	res := dto.ActivityResponse{
		ID:            a.ID,
		Title:         a.Title,
		Type:          a.Type,
		DistanceM:     a.DistanceM,
		DurationS:     a.DurationS,
		AvgPaceSPerKm: a.AvgPaceSPerKm,
		StartedAt:     a.StartedAt,
		IsManual:      a.IsManual,
	}
	if withRoute {
		res.Route = make([]dto.RoutePoint, 0, len(a.Route))
		for _, p := range a.Route {
			res.Route = append(res.Route, dto.RoutePoint{Lat: p.Lat, Lng: p.Lng, T: p.T})
		}
	}
	return res
}
