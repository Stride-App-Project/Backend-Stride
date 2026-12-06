package model

import "time"

// User = satu baris di tabel "users".
type User struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	Name           string    `gorm:"size:100;not null" json:"name"`
	Email          string    `gorm:"size:150;uniqueIndex;not null" json:"email"`
	PasswordHash   string    `gorm:"not null" json:"-"` // json:"-" = tidak pernah dikirim ke client
	PhotoURL       string    `gorm:"size:255;not null;default:''" json:"photo_url"`
	WeightKg       float64   `gorm:"not null;default:0" json:"weight_kg"`        // untuk estimasi kalori
	WeeklyTargetKm float64   `gorm:"not null;default:0" json:"weekly_target_km"` // target pribadi
	CreatedAt      time.Time `json:"created_at"`
}
