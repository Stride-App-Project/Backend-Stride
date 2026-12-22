package repository

import (
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
)

// Satu baris urutan feed: jenis item, ID-nya, dan waktu yang dipakai untuk mengurutkan.
// Nama field dicocokkan dengan nama kolom hasil query (kind, id, sort_at).
type FeedRef struct {
	Kind   string
	ID     uint
	SortAt time.Time
}

// Aktivitas: semua yang public, milik orang yang diikuti dengan visibilitas followers, atau milik sendiri.
const feedActivityBranch = `
	SELECT CAST('activity' AS text) AS kind, id, started_at AS sort_at
	FROM activities
	WHERE visibility = ?
	   OR (user_id IN (SELECT followee_id FROM follows WHERE follower_id = ?) AND visibility = ?)
	   OR user_id = ?`

// Post: aturan visibilitasnya sama persis dengan aktivitas.
const feedPostBranch = `
	SELECT CAST('post' AS text) AS kind, id, created_at AS sort_at
	FROM posts
	WHERE visibility = ?
	   OR (user_id IN (SELECT followee_id FROM follows WHERE follower_id = ?) AND visibility = ?)
	   OR user_id = ?`

// feedQuery menyusun query UNION sesuai jenis yang diminta ("" = semua, "activity", atau "post").
// Mengembalikan query dan jumlah cabangnya. Tiap cabang membutuhkan empat argumen
// (public, viewer, followers, viewer), diikuti LIMIT dan OFFSET di akhir.
func feedQuery(kind string) (string, int) {
	branches := make([]string, 0, 2)
	if kind == "" || kind == "activity" {
		branches = append(branches, feedActivityBranch)
	}
	if kind == "" || kind == "post" {
		branches = append(branches, feedPostBranch)
	}

	query := `SELECT kind, id, sort_at FROM (` + strings.Join(branches, "\n\tUNION ALL") + `
) AS feed
ORDER BY sort_at DESC, kind ASC, id DESC
LIMIT ? OFFSET ?`
	return query, len(branches)
}

type FeedRepository struct {
	db *gorm.DB
}

func NewFeedRepository(db *gorm.DB) *FeedRepository {
	return &FeedRepository{db: db}
}

// Refs mengembalikan satu halaman urutan feed (aktivitas dan post tercampur), terbaru dulu.
// Isi lengkap tiap item diambil terpisah lewat ActivitiesByIDs dan PostsByIDs.
func (r *FeedRepository) Refs(viewerID uint, kind string, limit, offset int) ([]FeedRef, error) {
	query, branches := feedQuery(kind)

	args := make([]interface{}, 0, branches*4+2)
	for i := 0; i < branches; i++ {
		args = append(args, model.VisibilityPublic, viewerID, model.VisibilityFollowers, viewerID)
	}
	args = append(args, limit, offset)

	var refs []FeedRef
	err := r.db.Raw(query, args...).Scan(&refs).Error
	return refs, err
}

// Aktivitas untuk banyak ID sekaligus (satu query). Kolom rute tidak diambil supaya ringan.
func (r *FeedRepository) ActivitiesByIDs(ids []uint) ([]model.Activity, error) {
	var items []model.Activity
	if len(ids) == 0 {
		return items, nil
	}
	err := r.db.Omit("route").Where("id IN ?", ids).Find(&items).Error
	return items, err
}

// Post untuk banyak ID sekaligus (satu query).
func (r *FeedRepository) PostsByIDs(ids []uint) ([]model.Post, error) {
	var items []model.Post
	if len(ids) == 0 {
		return items, nil
	}
	err := r.db.Where("id IN ?", ids).Find(&items).Error
	return items, err
}
