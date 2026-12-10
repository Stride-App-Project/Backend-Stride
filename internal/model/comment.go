package model

import "time"

// Comment = satu baris di tabel "comments".
type Comment struct {
	ID         uint   `gorm:"primaryKey"`
	ActivityID uint   `gorm:"not null;index"`
	UserID     uint   `gorm:"not null;index"`
	Content    string `gorm:"size:500;not null"`
	CreatedAt  time.Time
}
