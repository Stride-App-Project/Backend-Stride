package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// Siapa yang boleh melihat sebuah aktivitas.
const (
	VisibilityPublic    = "public"    // semua user yang login
	VisibilityFollowers = "followers" // hanya yang mengikuti pemilik (default)
	VisibilityPrivate   = "private"   // hanya pemilik
)

// Satu titik GPS di rute.
type RoutePoint struct {
	Lat float64   `json:"lat"`
	Lng float64   `json:"lng"`
	T   time.Time `json:"t"`
}

// RoutePoints disimpan sebagai satu kolom JSONB di PostgreSQL.
// Value() dan Scan() adalah "penerjemah" antara slice Go dan JSON di database.
type RoutePoints []RoutePoint

func (r RoutePoints) Value() (driver.Value, error) {
	if r == nil {
		return "[]", nil
	}
	b, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (r *RoutePoints) Scan(value interface{}) error {
	if value == nil {
		*r = RoutePoints{}
		return nil
	}
	var b []byte
	switch v := value.(type) {
	case []byte:
		b = v
	case string:
		b = []byte(v)
	default:
		return fmt.Errorf("tipe route tidak didukung: %T", value)
	}
	return json.Unmarshal(b, r)
}

// Activity = satu baris di tabel "activities".
type Activity struct {
	ID            uint        `gorm:"primaryKey"`
	UserID        uint        `gorm:"index;not null"`
	Title         string      `gorm:"size:100;not null"`
	Type          string      `gorm:"size:20;not null"` // run | walk | cycle
	DistanceM     float64     `gorm:"not null"`
	DurationS     int         `gorm:"not null"`
	AvgPaceSPerKm int         `gorm:"not null"`
	StartedAt     time.Time   `gorm:"index;not null"`
	Route         RoutePoints `gorm:"type:jsonb"`
	IsManual      bool        `gorm:"not null;default:false"`
	Visibility    string      `gorm:"size:10;not null;default:'followers'"`
	CreatedAt     time.Time
}
