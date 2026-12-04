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
type CreateActivityRequest struct {
	Title     string       `json:"title" binding:"required,max=100"`
	Type      string       `json:"type" binding:"required,oneof=run walk cycle"`
	StartedAt time.Time    `json:"started_at" binding:"required"`
	DurationS int          `json:"duration_s" binding:"required,gt=0"`
	DistanceM float64      `json:"distance_m" binding:"gte=0"`
	Route     []RoutePoint `json:"route" binding:"omitempty,dive"`
}

// Data untuk mengubah aktivitas. Field boleh dikirim salah satu atau dua-duanya.
// Pakai pointer supaya bisa dibedakan antara "tidak dikirim" dan "dikirim kosong".
type UpdateActivityRequest struct {
	Title *string `json:"title" binding:"omitempty,max=100"`
	Type  *string `json:"type" binding:"omitempty,oneof=run walk cycle"`
}

// Balasan aktivitas. Di daftar riwayat "route" dikosongkan (omitempty) supaya ringan.
type ActivityResponse struct {
	ID            uint         `json:"id"`
	Title         string       `json:"title"`
	Type          string       `json:"type"`
	DistanceM     float64      `json:"distance_m"`
	DurationS     int          `json:"duration_s"`
	AvgPaceSPerKm int          `json:"avg_pace_s_per_km"`
	StartedAt     time.Time    `json:"started_at"`
	IsManual      bool         `json:"is_manual"`
	Route         []RoutePoint `json:"route,omitempty"`
}
