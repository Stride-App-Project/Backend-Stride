package repository

import (
	"time"

	"gorm.io/gorm"
)

// Satu baris hasil papan peringkat. Nama field dicocokkan dengan nama kolom hasil query.
type LeaderRow struct {
	UserID        uint
	Name          string
	PhotoURL      string
	DistanceM     float64
	DurationS     int64
	ActivityCount int64
}

type LeaderboardRepository struct {
	db *gorm.DB
}

func NewLeaderboardRepository(db *gorm.DB) *LeaderboardRepository {
	return &LeaderboardRepository{db: db}
}

// Group mengembalikan viewer + semua orang yang diikuti viewer, sudah terurut dari peringkat teratas.
// Hanya aktivitas dalam rentang [from, to) dan dengan visibilitas yang diizinkan yang dihitung.
// LEFT JOIN membuat orang tanpa aktivitas tetap muncul dengan nilai 0.
//
// metric: distance | duration | count. activityType boleh kosong (semua jenis).
func (r *LeaderboardRepository) Group(
	viewerID uint,
	from, to time.Time,
	visibilities []string,
	activityType, metric string,
) ([]LeaderRow, error) {
	// Nama kolom urutan dipilih dari daftar tetap (bukan input user), jadi aman disambung ke query.
	orderCol := "distance_m"
	switch metric {
	case "duration":
		orderCol = "duration_s"
	case "count":
		orderCol = "activity_count"
	}

	args := []interface{}{from, to, visibilities}
	typeFilter := ""
	if activityType != "" {
		typeFilter = " AND a.type = ?"
		args = append(args, activityType)
	}
	args = append(args, viewerID, viewerID)

	query := `
		SELECT u.id AS user_id,
		       u.name AS name,
		       u.photo_url AS photo_url,
		       COALESCE(SUM(a.distance_m), 0) AS distance_m,
		       COALESCE(SUM(a.duration_s), 0) AS duration_s,
		       COUNT(a.id)                    AS activity_count
		FROM users u
		LEFT JOIN activities a
		       ON a.user_id = u.id
		      AND a.started_at >= ? AND a.started_at < ?
		      AND a.visibility IN ?` + typeFilter + `
		WHERE u.id = ? OR u.id IN (SELECT followee_id FROM follows WHERE follower_id = ?)
		GROUP BY u.id, u.name, u.photo_url
		ORDER BY ` + orderCol + ` DESC, u.name ASC, u.id ASC`

	var rows []LeaderRow
	err := r.db.Raw(query, args...).Scan(&rows).Error
	return rows, err
}
