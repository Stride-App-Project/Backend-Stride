package model

import "time"

// Post = satu postingan gambar (bukan aktivitas rute). Visibilitasnya memakai aturan yang sama
// dengan aktivitas: public, followers (default), private.
type Post struct {
	ID         uint      `gorm:"primaryKey"`
	UserID     uint      `gorm:"not null;index:idx_post_user_created,priority:1"`
	Caption    string    `gorm:"size:1000;not null;default:''"`
	Visibility string    `gorm:"size:10;not null;default:'followers'"`
	CreatedAt  time.Time `gorm:"index:idx_post_user_created,priority:2"`
}

// PostImage = satu gambar milik sebuah post. Position menentukan urutan tampil (mulai dari 0).
type PostImage struct {
	ID        uint   `gorm:"primaryKey"`
	PostID    uint   `gorm:"not null;index"`
	FileName  string `gorm:"size:64;not null"`
	Width     int    `gorm:"not null"`
	Height    int    `gorm:"not null"`
	Position  int    `gorm:"not null"`
	CreatedAt time.Time
}
