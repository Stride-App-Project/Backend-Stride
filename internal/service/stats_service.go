package service

import (
	"errors"
	"math"
	"time"

	"gorm.io/gorm"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/dto"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/repository"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/util"
)

const defaultTimezone = "Asia/Jakarta"

var (
	ErrInvalidPeriod   = errors.New("period harus week atau month")
	ErrInvalidDate     = errors.New("date harus berformat YYYY-MM-DD")
	ErrInvalidTimezone = errors.New("tz tidak dikenal, contoh: Asia/Jakarta")
)

type StatsService struct {
	users      *repository.UserRepository
	activities *repository.ActivityRepository
}

func NewStatsService(users *repository.UserRepository, activities *repository.ActivityRepository) *StatsService {
	return &StatsService{users: users, activities: activities}
}

// Penjumlahan per hari. kcal sengaja disimpan belum dibulatkan, dibulatkan sekali di akhir.
type dayAgg struct {
	distance float64
	duration int64
	count    int64
	kcal     float64
}

// Summary membuat ringkasan satu minggu (Senin-Minggu) atau satu bulan kalender.
// date = tanggal acuan (kosong = hari ini), tz = zona waktu user.
func (s *StatsService) Summary(userID uint, period, dateStr, tz string) (*dto.SummaryResponse, error) {
	if period == "" {
		period = "week"
	}
	if tz == "" {
		tz = defaultTimezone
	}

	loc, err := time.LoadLocation(tz)
	if err != nil {
		return nil, ErrInvalidTimezone
	}

	// ref = tanggal acuan, jam 00.00 di zona waktu user.
	var ref time.Time
	if dateStr == "" {
		now := time.Now().In(loc)
		ref = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	} else {
		ref, err = time.ParseInLocation("2006-01-02", dateStr, loc)
		if err != nil {
			return nil, ErrInvalidDate
		}
	}

	start, end, err := periodRange(period, ref)
	if err != nil {
		return nil, err
	}

	// Berat badan dipakai untuk kalori, dan target mingguan untuk progres.
	user, err := s.users.FindByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	weight := user.WeightKg
	hasWeight := weight > 0

	rows, err := s.activities.DailyTotals(userID, start.UTC(), end.UTC(), loc.String())
	if err != nil {
		return nil, err
	}

	// Satu hari bisa punya beberapa baris (satu per jenis aktivitas), jadi dijumlahkan dulu.
	byDay := make(map[string]*dayAgg, len(rows))
	for _, row := range rows {
		agg := byDay[row.Day]
		if agg == nil {
			agg = &dayAgg{}
			byDay[row.Day] = agg
		}
		agg.distance += row.DistanceM
		agg.duration += row.DurationS
		agg.count += row.ActivityCount
		agg.kcal += util.EstimateCalories(weight, row.DistanceM, row.Type)
	}

	// Satu entri per hari, termasuk hari tanpa aktivitas (nilai 0), supaya grafik tinggal dipakai.
	days := make([]dto.DaySummary, 0, 31)
	var total dayAgg
	for d := start; d.Before(end); d = d.AddDate(0, 0, 1) {
		key := d.Format("2006-01-02")

		var agg dayAgg
		if found := byDay[key]; found != nil {
			agg = *found
		}

		day := dto.DaySummary{
			Date:       key,
			DistanceM:  agg.distance,
			DurationS:  agg.duration,
			Activities: agg.count,
		}
		if hasWeight {
			kcal := util.RoundKcal(agg.kcal)
			day.Calories = &kcal
		}
		days = append(days, day)

		total.distance += agg.distance
		total.duration += agg.duration
		total.count += agg.count
		total.kcal += agg.kcal
	}

	totals := dto.SummaryTotals{
		DistanceM:     total.distance,
		DurationS:     total.duration,
		Activities:    total.count,
		AvgPaceSPerKm: util.PaceSecPerKm(total.distance, int(total.duration)),
	}
	if hasWeight {
		kcal := util.RoundKcal(total.kcal)
		totals.Calories = &kcal
	}

	res := &dto.SummaryResponse{
		Period:            period,
		From:              start.Format("2006-01-02"),
		To:                end.AddDate(0, 0, -1).Format("2006-01-02"),
		Timezone:          loc.String(),
		CaloriesAvailable: hasWeight,
		Totals:            totals,
		Days:              days,
	}

	// Progres target hanya untuk ringkasan mingguan.
	if period == "week" && user.WeeklyTargetKm > 0 {
		doneKm := total.distance / 1000
		res.Target = &dto.TargetProgress{
			TargetKm: user.WeeklyTargetKm,
			DoneKm:   round(doneKm, 2),
			Percent:  round(doneKm/user.WeeklyTargetKm*100, 1),
		}
	}

	return res, nil
}

// periodRange mengembalikan [start, end) untuk minggu (Senin sebagai hari pertama) atau bulan.
// ref harus jam 00.00 di zona waktu yang dipakai.
func periodRange(period string, ref time.Time) (time.Time, time.Time, error) {
	switch period {
	case "week":
		offset := (int(ref.Weekday()) + 6) % 7 // Senin = 0, Minggu = 6
		start := ref.AddDate(0, 0, -offset)
		return start, start.AddDate(0, 0, 7), nil
	case "month":
		start := time.Date(ref.Year(), ref.Month(), 1, 0, 0, 0, 0, ref.Location())
		return start, start.AddDate(0, 1, 0), nil
	default:
		return time.Time{}, time.Time{}, ErrInvalidPeriod
	}
}

func round(v float64, places int) float64 {
	p := math.Pow(10, float64(places))
	return math.Round(v*p) / p
}
