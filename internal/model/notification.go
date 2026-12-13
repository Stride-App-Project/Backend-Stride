package model

import "time"

// Jenis notifikasi.
const (
	NotifFollow  = "follow"  // seseorang mulai mengikuti kamu
	NotifLike    = "like"    // seseorang menyukai aktivitasmu
	NotifComment = "comment" // seseorang mengomentari aktivitasmu
)

// Notification = satu baris di tabel "notifications".
// UserID = penerima, ActorID = orang yang melakukan aksinya.
type Notification struct {
	ID         uint       `gorm:"primaryKey"`
	UserID     uint       `gorm:"not null;index:idx_notif_user_created,priority:1"`
	ActorID    uint       `gorm:"not null"`
	Type       string     `gorm:"size:20;not null"`
	ActivityID *uint      `gorm:"index"` // kosong untuk notifikasi follow
	Preview    string     `gorm:"size:100;not null;default:''"` // potongan isi komentar
	ReadAt     *time.Time // kosong = belum dibaca
	CreatedAt  time.Time  `gorm:"index:idx_notif_user_created,priority:2"`
}
