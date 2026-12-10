package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/dto"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/middleware"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/service"
)

type EngagementHandler struct {
	engagement *service.EngagementService
}

func NewEngagementHandler(engagement *service.EngagementService) *EngagementHandler {
	return &EngagementHandler{engagement: engagement}
}

// POST /activities/:id/like
func (h *EngagementHandler) Like(c *gin.Context) {
	activityID, ok := parseID(c)
	if !ok {
		return
	}
	viewerID := c.GetUint(middleware.UserIDKey)

	res, err := h.engagement.Like(viewerID, activityID)
	if err != nil {
		respondEngagementError(c, err, "suka aktivitas gagal")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

// DELETE /activities/:id/like
func (h *EngagementHandler) Unlike(c *gin.Context) {
	activityID, ok := parseID(c)
	if !ok {
		return
	}
	viewerID := c.GetUint(middleware.UserIDKey)

	res, err := h.engagement.Unlike(viewerID, activityID)
	if err != nil {
		respondEngagementError(c, err, "batal suka gagal")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

// GET /activities/:id/likes
func (h *EngagementHandler) Likers(c *gin.Context) {
	activityID, ok := parseID(c)
	if !ok {
		return
	}
	page, limit := parsePage(c)
	viewerID := c.GetUint(middleware.UserIDKey)

	items, err := h.engagement.Likers(viewerID, activityID, page, limit)
	if err != nil {
		respondEngagementError(c, err, "ambil daftar suka gagal")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "page": page, "limit": limit})
}

// POST /activities/:id/comments
func (h *EngagementHandler) AddComment(c *gin.Context) {
	activityID, ok := parseID(c)
	if !ok {
		return
	}

	var req dto.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "data tidak valid: isi komentar wajib, maksimal 500 karakter"})
		return
	}

	viewerID := c.GetUint(middleware.UserIDKey)
	res, err := h.engagement.AddComment(viewerID, activityID, req.Content)
	if err != nil {
		respondEngagementError(c, err, "tambah komentar gagal")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": res})
}

// GET /activities/:id/comments
func (h *EngagementHandler) Comments(c *gin.Context) {
	activityID, ok := parseID(c)
	if !ok {
		return
	}
	page, limit := parsePage(c)
	viewerID := c.GetUint(middleware.UserIDKey)

	items, err := h.engagement.Comments(viewerID, activityID, page, limit)
	if err != nil {
		respondEngagementError(c, err, "ambil komentar gagal")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "page": page, "limit": limit})
}

// DELETE /comments/:id
func (h *EngagementHandler) DeleteComment(c *gin.Context) {
	commentID, ok := parseID(c)
	if !ok {
		return
	}
	viewerID := c.GetUint(middleware.UserIDKey)

	if err := h.engagement.DeleteComment(viewerID, commentID); err != nil {
		respondEngagementError(c, err, "hapus komentar gagal")
		return
	}
	c.Status(http.StatusNoContent)
}

func respondEngagementError(c *gin.Context, err error, logMsg string) {
	switch {
	case errors.Is(err, service.ErrActivityNotFound), errors.Is(err, service.ErrCommentNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrEmptyComment):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Println(logMsg+":", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
	}
}
