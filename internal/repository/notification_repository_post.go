package repository

import "github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"

// Tambahan untuk notifikasi yang terkait post. Aturannya sama dengan versi aktivitas
// di notification_repository.go, hanya memakai kolom post_id.

func (r *NotificationRepository) ExistsPost(recipientID, actorID uint, typ string, postID uint) (bool, error) {
	var n int64
	err := r.db.Model(&model.Notification{}).
		Where("user_id = ? AND actor_id = ? AND type = ? AND post_id = ?", recipientID, actorID, typ, postID).
		Count(&n).Error
	return n > 0, err
}

// DeletePost menarik notifikasi post saat aksinya dibatalkan (batal suka).
func (r *NotificationRepository) DeletePost(recipientID, actorID uint, typ string, postID uint) error {
	return r.db.
		Where("user_id = ? AND actor_id = ? AND type = ? AND post_id = ?", recipientID, actorID, typ, postID).
		Delete(&model.Notification{}).Error
}
