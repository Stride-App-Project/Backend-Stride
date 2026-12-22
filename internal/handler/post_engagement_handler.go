package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/dto"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/middleware"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/service"
)

type PostEngagementHandler struct {
	engagement *service.PostEngagementService
}

func NewPostEngagementHandler(engagement *service.PostEngagementService) *PostEngagementHandler {
	return &PostEngagementHandler{engagement: engagement}
}

// POST /posts/:id/like
func (h *PostEngagementHandler) Like(c *gin.Context) {
	postID, ok := parseID(c)
	if !ok {
		return
	}
	viewerID := c.GetUint(middleware.UserIDKey)

	res, err := h.engagement.Like(viewerID, postID)
	if err != nil {
		respondPostEngagementError(c, err, "suka post gagal")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

// DELETE /posts/:id/like
func (h *PostEngagementHandler) Unlike(c *gin.Context) {
	postID, ok := parseID(c)
	if !ok {
		return
	}
	viewerID := c.GetUint(middleware.UserIDKey)

	res, err := h.engagement.Unlike(viewerID, postID)
	if err != nil {
		respondPostEngagementError(c, err, "batal suka post gagal")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

// GET /posts/:id/likes
func (h *PostEngagementHandler) Likers(c *gin.Context) {
	postID, ok := parseID(c)
	if !ok {
		return
	}
	page, limit := parsePage(c)
	viewerID := c.GetUint(middleware.UserIDKey)

	items, err := h.engagement.Likers(viewerID, postID, page, limit)
	if err != nil {
		respondPostEngagementError(c, err, "ambil daftar suka post gagal")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "page": page, "limit": limit})
}

// POST /posts/:id/comments
func (h *PostEngagementHandler) AddComment(c *gin.Context) {
	postID, ok := parseID(c)
	if !ok {
		return
	}

	var req dto.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "data tidak valid: isi komentar wajib, maksimal 500 karakter"})
		return
	}

	viewerID := c.GetUint(middleware.UserIDKey)
	res, err := h.engagement.AddComment(viewerID, postID, req.Content)
	if err != nil {
		respondPostEngagementError(c, err, "tambah komentar post gagal")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": res})
}

// GET /posts/:id/comments
func (h *PostEngagementHandler) Comments(c *gin.Context) {
	postID, ok := parseID(c)
	if !ok {
		return
	}
	page, limit := parsePage(c)
	viewerID := c.GetUint(middleware.UserIDKey)

	items, err := h.engagement.Comments(viewerID, postID, page, limit)
	if err != nil {
		respondPostEngagementError(c, err, "ambil komentar post gagal")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "page": page, "limit": limit})
}

// DELETE /posts/:id/comments/:commentId
func (h *PostEngagementHandler) DeleteComment(c *gin.Context) {
	postID, ok := parseID(c)
	if !ok {
		return
	}
	commentID, err := strconv.ParseUint(c.Param("commentId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id komentar tidak valid"})
		return
	}
	viewerID := c.GetUint(middleware.UserIDKey)

	if err := h.engagement.DeleteComment(viewerID, postID, uint(commentID)); err != nil {
		respondPostEngagementError(c, err, "hapus komentar post gagal")
		return
	}
	c.Status(http.StatusNoContent)
}

func respondPostEngagementError(c *gin.Context, err error, logMsg string) {
	switch {
	case errors.Is(err, service.ErrPostNotFound), errors.Is(err, service.ErrCommentNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrEmptyComment):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Println(logMsg+":", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
	}
}
