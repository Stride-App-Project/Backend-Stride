package handler

import (
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/dto"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/middleware"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/service"
)

type NotificationHandler struct {
	notifications *service.NotificationService
}

func NewNotificationHandler(notifications *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{notifications: notifications}
}

// GET /notifications?page=1&limit=20&unread=true
func (h *NotificationHandler) List(c *gin.Context) {
	page, limit := parsePage(c)
	unreadOnly := c.Query("unread") == "true"
	userID := c.GetUint(middleware.UserIDKey)

	items, err := h.notifications.List(userID, unreadOnly, page, limit)
	if err != nil {
		log.Println("ambil notifikasi gagal:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "page": page, "limit": limit})
}

// GET /notifications/unread-count  (untuk badge angka di ikon lonceng)
func (h *NotificationHandler) UnreadCount(c *gin.Context) {
	userID := c.GetUint(middleware.UserIDKey)

	count, err := h.notifications.UnreadCount(userID)
	if err != nil {
		log.Println("hitung notifikasi gagal:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"unread_count": count}})
}

// POST /notifications/read
// Body opsional: { "ids": [1, 2] }. Tanpa body (atau ids kosong) = tandai semua sudah dibaca.
func (h *NotificationHandler) Read(c *gin.Context) {
	var req dto.MarkReadRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "data tidak valid: ids berisi angka positif, maksimal 100"})
		return
	}

	userID := c.GetUint(middleware.UserIDKey)
	unread, err := h.notifications.MarkRead(userID, req.IDs)
	if err != nil {
		log.Println("tandai notifikasi gagal:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"unread_count": unread}})
}
