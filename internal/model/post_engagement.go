package model

import "time"

// PostLike = satu baris di tabel "post_likes": UserID menyukai PostID.
// Pasangan (user, post) unik. Dibuat terpisah dari tabel "likes" milik aktivitas.
type PostLike struct {
	ID        uint `gorm:"primaryKey"`
	UserID    uint `gorm:"not null;uniqueIndex:idx_postlike_pair"`
	PostID    uint `gorm:"not null;uniqueIndex:idx_postlike_pair;index"`
	CreatedAt time.Time
}

// PostComment = satu baris di tabel "post_comments".
type PostComment struct {
	ID        uint   `gorm:"primaryKey"`
	PostID    uint   `gorm:"not null;index"`
	UserID    uint   `gorm:"not null;index"`
	Content   string `gorm:"size:500;not null"`
	CreatedAt time.Time
}
