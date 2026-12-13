package repository

import (
	"gorm.io/gorm"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
)

type NotificationRepository struct {
	db *gorm.DB
}

func NewNotificationRepository(db *gorm.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

func (r *NotificationRepository) Create(n *model.Notification) error {
	return r.db.Create(n).Error
}

// Exists: apakah notifikasi yang sama persis sudah ada (activityID 0 = tanpa aktivitas).
func (r *NotificationRepository) Exists(recipientID, actorID uint, typ string, activityID uint) (bool, error) {
	var n int64
	q := r.db.Model(&model.Notification{}).
		Where("user_id = ? AND actor_id = ? AND type = ?", recipientID, actorID, typ)
	if activityID != 0 {
		q = q.Where("activity_id = ?", activityID)
	}
	err := q.Count(&n).Error
	return n > 0, err
}

// Delete menarik notifikasi (misalnya saat batal suka atau berhenti mengikuti).
func (r *NotificationRepository) Delete(recipientID, actorID uint, typ string, activityID uint) error {
	q := r.db.Where("user_id = ? AND actor_id = ? AND type = ?", recipientID, actorID, typ)
	if activityID != 0 {
		q = q.Where("activity_id = ?", activityID)
	}
	return q.Delete(&model.Notification{}).Error
}

// Daftar notifikasi milik user, yang terbaru dulu.
func (r *NotificationRepository) List(userID uint, unreadOnly bool, limit, offset int) ([]model.Notification, error) {
	var items []model.Notification
	q := r.db.Where("user_id = ?", userID)
	if unreadOnly {
		q = q.Where("read_at IS NULL")
	}
	err := q.Order("created_at DESC, id DESC").Limit(limit).Offset(offset).Find(&items).Error
	return items, err
}

func (r *NotificationRepository) CountUnread(userID uint) (int64, error) {
	var n int64
	err := r.db.Model(&model.Notification{}).
		Where("user_id = ? AND read_at IS NULL", userID).
		Count(&n).Error
	return n, err
}

// Menandai notifikasi tertentu (milik user itu saja) sudah dibaca. ID milik orang lain diabaikan.
func (r *NotificationRepository) MarkRead(userID uint, ids []uint) error {
	return r.db.Model(&model.Notification{}).
		Where("user_id = ? AND id IN ? AND read_at IS NULL", userID, ids).
		Update("read_at", gorm.Expr("NOW()")).Error
}

func (r *NotificationRepository) MarkAllRead(userID uint) error {
	return r.db.Model(&model.Notification{}).
		Where("user_id = ? AND read_at IS NULL", userID).
		Update("read_at", gorm.Expr("NOW()")).Error
}
