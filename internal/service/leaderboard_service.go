package service

import (
	"errors"
	"time"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/dto"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/repository"
)

var (
	ErrInvalidMetric = errors.New("metric harus distance, duration, atau count")
	ErrInvalidType   = errors.New("type harus run, walk, atau cycle")
)

type LeaderboardService struct {
	repo *repository.LeaderboardRepository
}

func NewLeaderboardService(repo *repository.LeaderboardRepository) *LeaderboardService {
	return &LeaderboardService{repo: repo}
}

// Leaderboard: peringkat kamu dan orang yang kamu ikuti pada satu minggu atau satu bulan.
// Aktivitas private tidak dihitung untuk siapa pun (termasuk milik sendiri),
// supaya peringkatnya sama di mata semua orang.
func (s *LeaderboardService) Leaderboard(
	viewerID uint,
	period, dateStr, tz, metric, activityType string,
	limit int,
) (*dto.LeaderboardResponse, error) {
	if metric == "" {
		metric = "distance"
	}
	if metric != "distance" && metric != "duration" && metric != "count" {
		return nil, ErrInvalidMetric
	}
	if activityType != "" && activityType != "run" && activityType != "walk" && activityType != "cycle" {
		return nil, ErrInvalidType
	}

	period, start, end, loc, err := resolvePeriod(period, dateStr, tz)
	if err != nil {
		return nil, err
	}

	visibilities := []string{model.VisibilityPublic, model.VisibilityFollowers}
	rows, err := s.repo.Group(viewerID, start.UTC(), end.UTC(), visibilities, activityType, metric)
	if err != nil {
		return nil, err
	}

	entries, me := buildEntries(rows, metric, viewerID)
	participants := len(entries)
	if limit > 0 && len(entries) > limit {
		entries = entries[:limit]
	}

	return &dto.LeaderboardResponse{
		Period:       period,
		From:         start.Format("2006-01-02"),
		To:           end.AddDate(0, 0, -1).Format("2006-01-02"),
		Timezone:     loc.String(),
		Metric:       metric,
		Type:         activityType,
		Participants: participants,
		Entries:      entries,
		Me:           me,
	}, nil
}

// resolvePeriod menerjemahkan period, date, dan tz menjadi rentang [start, end) di zona waktu user.
func resolvePeriod(period, dateStr, tz string) (string, time.Time, time.Time, *time.Location, error) {
	if period == "" {
		period = "week"
	}
	if tz == "" {
		tz = defaultTimezone
	}

	loc, err := time.LoadLocation(tz)
	if err != nil {
		return "", time.Time{}, time.Time{}, nil, ErrInvalidTimezone
	}

	var ref time.Time
	if dateStr == "" {
		now := time.Now().In(loc)
		ref = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	} else {
		ref, err = time.ParseInLocation("2006-01-02", dateStr, loc)
		if err != nil {
			return "", time.Time{}, time.Time{}, nil, ErrInvalidDate
		}
	}

	start, end, err := periodRange(period, ref)
	if err != nil {
		return "", time.Time{}, time.Time{}, nil, err
	}
	return period, start, end, loc, nil
}

// buildEntries memberi peringkat pada baris yang sudah terurut.
// Nilai yang sama mendapat peringkat yang sama (1, 2, 2, 4).
func buildEntries(rows []repository.LeaderRow, metric string, meID uint) ([]dto.LeaderboardEntry, *dto.LeaderboardEntry) {
	entries := make([]dto.LeaderboardEntry, 0, len(rows))
	var me *dto.LeaderboardEntry

	rank := 0
	var prev float64
	for i, row := range rows {
		v := metricValue(row, metric)
		if i == 0 || v != prev {
			rank = i + 1
		}
		prev = v

		e := dto.LeaderboardEntry{
			Rank: rank,
			User: dto.ActivityOwner{
				ID:       row.UserID,
				Name:     row.Name,
				PhotoURL: row.PhotoURL,
			},
			DistanceM:  row.DistanceM,
			DurationS:  row.DurationS,
			Activities: row.ActivityCount,
			IsMe:       row.UserID == meID,
		}
		entries = append(entries, e)
		if e.IsMe {
			mine := e
			me = &mine
		}
	}
	return entries, me
}

func metricValue(row repository.LeaderRow, metric string) float64 {
	switch metric {
	case "duration":
		return float64(row.DurationS)
	case "count":
		return float64(row.ActivityCount)
	default:
		return row.DistanceM
	}
}
