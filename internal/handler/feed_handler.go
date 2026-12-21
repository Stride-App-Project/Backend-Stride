package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/middleware"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/service"
)

type FeedHandler struct {
	feed *service.FeedService
}

func NewFeedHandler(feed *service.FeedService) *FeedHandler {
	return &FeedHandler{feed: feed}
}

// GET /feed?page=1&limit=20&kind=activity|post
// Aktivitas dan post tercampur, terbaru dulu. Tiap item punya field "kind".
// kind opsional: kosong = semua, activity = hanya aktivitas, post = hanya post.
func (h *FeedHandler) Get(c *gin.Context) {
	page, limit := parsePage(c)
	viewerID := c.GetUint(middleware.UserIDKey)

	items, err := h.feed.Feed(viewerID, c.Query("kind"), page, limit)
	if err != nil {
		if errors.Is(err, service.ErrInvalidKind) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		log.Println("ambil feed gagal:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": items, "page": page, "limit": limit})
}
