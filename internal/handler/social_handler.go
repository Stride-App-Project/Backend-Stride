package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/middleware"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/service"
)

type SocialHandler struct {
	social *service.SocialService
}

func NewSocialHandler(social *service.SocialService) *SocialHandler {
	return &SocialHandler{social: social}
}

// GET /users?q=rina&page=1&limit=20
func (h *SocialHandler) Search(c *gin.Context) {
	page, limit := parsePage(c)
	viewerID := c.GetUint(middleware.UserIDKey)

	items, err := h.social.Search(viewerID, c.Query("q"), page, limit)
	if err != nil {
		respondSocialError(c, err, "cari user gagal")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "page": page, "limit": limit})
}

// GET /users/:id
func (h *SocialHandler) Profile(c *gin.Context) {
	targetID, ok := parseUserID(c)
	if !ok {
		return
	}
	viewerID := c.GetUint(middleware.UserIDKey)

	res, err := h.social.Profile(viewerID, targetID)
	if err != nil {
		respondSocialError(c, err, "ambil profil user gagal")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

// POST /users/:id/follow
func (h *SocialHandler) Follow(c *gin.Context) {
	targetID, ok := parseUserID(c)
	if !ok {
		return
	}
	userID := c.GetUint(middleware.UserIDKey)

	if err := h.social.Follow(userID, targetID); err != nil {
		respondSocialError(c, err, "ikuti user gagal")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"is_following": true}})
}

// DELETE /users/:id/follow
func (h *SocialHandler) Unfollow(c *gin.Context) {
	targetID, ok := parseUserID(c)
	if !ok {
		return
	}
	userID := c.GetUint(middleware.UserIDKey)

	if err := h.social.Unfollow(userID, targetID); err != nil {
		respondSocialError(c, err, "berhenti mengikuti gagal")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"is_following": false}})
}

// GET /users/:id/followers
func (h *SocialHandler) Followers(c *gin.Context) {
	targetID, ok := parseUserID(c)
	if !ok {
		return
	}
	page, limit := parsePage(c)
	viewerID := c.GetUint(middleware.UserIDKey)

	items, err := h.social.Followers(viewerID, targetID, page, limit)
	if err != nil {
		respondSocialError(c, err, "ambil pengikut gagal")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "page": page, "limit": limit})
}

// GET /users/:id/following
func (h *SocialHandler) Following(c *gin.Context) {
	targetID, ok := parseUserID(c)
	if !ok {
		return
	}
	page, limit := parsePage(c)
	viewerID := c.GetUint(middleware.UserIDKey)

	items, err := h.social.Following(viewerID, targetID, page, limit)
	if err != nil {
		respondSocialError(c, err, "ambil daftar diikuti gagal")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "page": page, "limit": limit})
}

// parseUserID membaca :id dari alamat. Kalau salah, langsung membalas 400.
func parseUserID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id tidak valid"})
		return 0, false
	}
	return uint(id), true
}

// parsePage membaca ?page= dan ?limit= dengan batas aman.
func parsePage(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return page, limit
}

func respondSocialError(c *gin.Context, err error, logMsg string) {
	switch {
	case errors.Is(err, service.ErrCannotFollowSelf), errors.Is(err, service.ErrQueryTooShort):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrUserNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		log.Println(logMsg+":", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
	}
}
