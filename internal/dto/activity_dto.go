package dto

import "time"

type RoutePoint struct {
	Lat float64   `json:"lat" binding:"gte=-90,lte=90"`
	Lng float64   `json:"lng" binding:"gte=-180,lte=180"`
	T   time.Time `json:"t"`
}

// Data yang dikirim Flutter saat menyimpan aktivitas.
// Kalau "route" berisi minimal 2 titik, jarak dihitung server dari rute.
// Kalau tidak ada rute (input manual), "distance_m" wajib diisi.
// "visibility" opsional: public | followers | private (default followers).
type CreateActivityRequest struct {
	Title      string       `json:"title" binding:"required,max=100"`
	Type       string       `json:"type" binding:"required,oneof=run walk cycle"`
	StartedAt  time.Time    `json:"started_at" binding:"required"`
	DurationS  int          `json:"duration_s" binding:"required,gt=0"`
	DistanceM  float64      `json:"distance_m" binding:"gte=0"`
	Route      []RoutePoint `json:"route" binding:"omitempty,dive"`
	Visibility string       `json:"visibility" binding:"omitempty,oneof=public followers private"`
}

// Data untuk mengubah aktivitas. Boleh kirim salah satu atau lebih.
// Pakai pointer supaya bisa dibedakan antara "tidak dikirim" dan "dikirim kosong".
type UpdateActivityRequest struct {
	Title      *string `json:"title" binding:"omitempty,max=100"`
	Type       *string `json:"type" binding:"omitempty,oneof=run walk cycle"`
	Visibility *string `json:"visibility" binding:"omitempty,oneof=public followers private"`
}

// Balasan aktivitas. Di daftar "route" dikosongkan (omitempty) supaya ringan.
//
// "calories" adalah estimasi kalori dan hanya muncul untuk pemilik aktivitas yang sudah
// mengisi berat badan. Aktivitas orang lain tidak membawa kalori (berat badan itu data pribadi).
type ActivityResponse struct {
	ID            uint         `json:"id"`
	Title         string       `json:"title"`
	Type          string       `json:"type"`
	DistanceM     float64      `json:"distance_m"`
	DurationS     int          `json:"duration_s"`
	AvgPaceSPerKm int          `json:"avg_pace_s_per_km"`
	StartedAt     time.Time    `json:"started_at"`
	IsManual      bool         `json:"is_manual"`
	Visibility    string       `json:"visibility"`
	Calories      *int         `json:"calories,omitempty"`
	Route         []RoutePoint `json:"route,omitempty"`
}

// Pemilik aktivitas (untuk feed, detail, komentar, dan daftar yang menyukai).
type ActivityOwner struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	PhotoURL string `json:"photo_url"`
}

// Aktivitas beserta pemiliknya dan jumlah suka/komentar. Field ActivityResponse ikut
// "diratakan" di JSON, jadi bentuknya sama seperti ActivityResponse ditambah field di bawah.
type FeedItem struct {
	ActivityResponse
	User         ActivityOwner `json:"user"`
	LikeCount    int64         `json:"like_count"`
	CommentCount int64         `json:"comment_count"`
	LikedByMe    bool          `json:"liked_by_me"`
}
