package model

import "time"

// Like = satu baris di tabel "likes": UserID menyukai ActivityID.
// Pasangan (user, aktivitas) unik, jadi satu user hanya bisa menyukai satu aktivitas satu kali.
type Like struct {
	ID         uint `gorm:"primaryKey"`
	UserID     uint `gorm:"not null;uniqueIndex:idx_like_pair"`
	ActivityID uint `gorm:"not null;uniqueIndex:idx_like_pair;index"`
	CreatedAt  time.Time
}
