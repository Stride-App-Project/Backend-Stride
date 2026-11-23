package model

import "time"

// User = satu baris di tabel "users".
type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Name         string    `gorm:"size:100;not null" json:"name"`
	Email        string    `gorm:"size:150;uniqueIndex;not null" json:"email"`
	PasswordHash string    `gorm:"not null" json:"-"` // json:"-" = tidak pernah dikirim ke client
	CreatedAt    time.Time `json:"created_at"`
}
