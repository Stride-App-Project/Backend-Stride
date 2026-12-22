package dto

import "time"

// Untuk like dan comment, tepat satu dari activity_id atau post_id yang ada.
// Notifikasi follow tidak membawa keduanya.
type NotificationResponse struct {
	ID            uint          `json:"id"`
	Type          string        `json:"type"` // follow | like | comment
	Actor         ActivityOwner `json:"actor"`
	ActivityID    *uint         `json:"activity_id,omitempty"`
	ActivityTitle string        `json:"activity_title,omitempty"`
	PostID        *uint         `json:"post_id,omitempty"`
	PostImageURL  string        `json:"post_image_url,omitempty"` // gambar pertama post, untuk thumbnail
	Preview       string        `json:"preview,omitempty"`        // potongan komentar
	IsRead        bool          `json:"is_read"`
	CreatedAt     time.Time     `json:"created_at"`
}

// Kosongkan "ids" (atau tidak kirim body) untuk menandai semua notifikasi sudah dibaca.
type MarkReadRequest struct {
	IDs []uint `json:"ids" binding:"omitempty,max=100,dive,gt=0"`
}
