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

type ActivityHandler struct {
	activities *service.ActivityService
}

func NewActivityHandler(activities *service.ActivityService) *ActivityHandler {
	return &ActivityHandler{activities: activities}
}

// POST /activities
func (h *ActivityHandler) Create(c *gin.Context) {
	var req dto.CreateActivityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "data tidak valid: " + err.Error()})
		return
	}

	userID := c.GetUint(middleware.UserIDKey)
	res, err := h.activities.Create(userID, req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidActivity) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		log.Println("simpan aktivitas gagal:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": res})
}

// GET /activities?page=1&limit=20  (riwayat milik sendiri)
func (h *ActivityHandler) List(c *gin.Context) {
	page, limit := parsePage(c)
	userID := c.GetUint(middleware.UserIDKey)

	items, err := h.activities.List(userID, page, limit)
	if err != nil {
		log.Println("ambil riwayat gagal:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": items, "page": page, "limit": limit})
}

// GET /activities/:id  (milik sendiri, atau milik orang lain kalau visibilitasnya mengizinkan)
func (h *ActivityHandler) GetByID(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	viewerID := c.GetUint(middleware.UserIDKey)
	res, err := h.activities.GetByID(viewerID, id)
	if err != nil {
		if errors.Is(err, service.ErrActivityNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		log.Println("ambil detail gagal:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": res})
}

// PUT /activities/:id  (ubah title, type, dan/atau visibility)
func (h *ActivityHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req dto.UpdateActivityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "data tidak valid: " + err.Error()})
		return
	}

	userID := c.GetUint(middleware.UserIDKey)
	res, err := h.activities.Update(userID, id, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNothingToUpdate), errors.Is(err, service.ErrEmptyTitle):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, service.ErrActivityNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		default:
			log.Println("ubah aktivitas gagal:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": res})
}

// DELETE /activities/:id
func (h *ActivityHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	userID := c.GetUint(middleware.UserIDKey)
	if err := h.activities.Delete(userID, id); err != nil {
		if errors.Is(err, service.ErrActivityNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		log.Println("hapus aktivitas gagal:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
		return
	}

	c.Status(http.StatusNoContent) // 204, tanpa isi
}

// GET /feed?page=1&limit=20  (aktivitas sendiri + orang yang diikuti)
func (h *ActivityHandler) Feed(c *gin.Context) {
	page, limit := parsePage(c)
	viewerID := c.GetUint(middleware.UserIDKey)

	items, err := h.activities.Feed(viewerID, page, limit)
	if err != nil {
		log.Println("ambil feed gagal:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": items, "page": page, "limit": limit})
}

// GET /users/:id/activities  (aktivitas seseorang yang boleh dilihat user yang login)
func (h *ActivityHandler) UserActivities(c *gin.Context) {
	ownerID, ok := parseID(c)
	if !ok {
		return
	}
	page, limit := parsePage(c)
	viewerID := c.GetUint(middleware.UserIDKey)

	items, err := h.activities.UserActivities(viewerID, ownerID, page, limit)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		log.Println("ambil aktivitas user gagal:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": items, "page": page, "limit": limit})
}

// parseID membaca :id dari alamat. Kalau salah, langsung membalas 400 dan mengembalikan false.
func parseID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id tidak valid"})
		return 0, false
	}
	return uint(id), true
}
