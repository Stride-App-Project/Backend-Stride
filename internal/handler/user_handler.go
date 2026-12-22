package handler

import (
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/dto"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/middleware"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/service"
)

type UserHandler struct {
	profile       *service.ProfileService
	images        *service.ImageService
	publicBaseURL string
}

func NewUserHandler(profile *service.ProfileService, images *service.ImageService, publicBaseURL string) *UserHandler {
	return &UserHandler{
		profile:       profile,
		images:        images,
		publicBaseURL: publicBaseURL,
	}
}

// GET /me  (wajib login): profil + total keseluruhan
func (h *UserHandler) GetMe(c *gin.Context) {
	userID := c.GetUint(middleware.UserIDKey)

	res, err := h.profile.Get(userID)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		log.Println("get me gagal:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": res})
}

// PUT /me  (wajib login): ubah nama, foto, berat badan, target mingguan
func (h *UserHandler) UpdateMe(c *gin.Context) {
	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "data tidak valid: " + err.Error()})
		return
	}

	userID := c.GetUint(middleware.UserIDKey)
	res, err := h.profile.Update(userID, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNoProfileChanges), errors.Is(err, service.ErrInvalidProfile):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, service.ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		default:
			log.Println("ubah profil gagal:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": res})
}

// POST /me/photo (wajib login): upload foto profil (multipart field: "photo")
func (h *UserHandler) UploadPhoto(c *gin.Context) {
	fileHeader, err := c.FormFile("photo")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file photo wajib dikirim"})
		return
	}

	f, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "gagal membuka file"})
		return
	}
	defer f.Close()

	stored, err := h.images.Process(f)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidImage), errors.Is(err, service.ErrImageTooLarge):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			log.Println("proses foto profil gagal:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memproses gambar"})
		}
		return
	}

	photoURL := fmt.Sprintf("%s/media/%s", h.publicBaseURL, stored.FileName)

	userID := c.GetUint(middleware.UserIDKey)
	res, err := h.profile.Update(userID, dto.UpdateProfileRequest{
		PhotoURL: &photoURL,
	})
	if err != nil {
		h.images.Delete(stored.FileName)
		if errors.Is(err, service.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		log.Println("upload foto profil gagal:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": res})
}
