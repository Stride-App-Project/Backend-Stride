package handler

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/dto"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/middleware"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/service"
)

// Batas ukuran request upload foto profil: 5 MB file + sedikit ruang untuk header multipart.
const maxProfilePhotoRequestBytes = 6 << 20

type UserHandler struct {
	profile       *service.ProfileService
	images        *service.ImageService
	publicBaseURL string
}

func NewUserHandler(profile *service.ProfileService, images *service.ImageService, publicBaseURL string) *UserHandler {
	return &UserHandler{
		profile:       profile,
		images:        images,
		publicBaseURL: strings.TrimRight(strings.TrimSpace(publicBaseURL), "/"),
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
	if !strings.HasPrefix(h.publicBaseURL, "http://") && !strings.HasPrefix(h.publicBaseURL, "https://") {
		log.Println("konfigurasi PUBLIC_BASE_URL tidak valid:", h.publicBaseURL)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "konfigurasi server tidak valid"})
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxProfilePhotoRequestBytes)

	fileHeader, err := c.FormFile("photo")
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) || strings.Contains(err.Error(), "request body too large") {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "ukuran foto terlalu besar: maksimal 5 MB"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "file photo wajib dikirim"})
		return
	}
	if c.Request.MultipartForm != nil {
		defer c.Request.MultipartForm.RemoveAll()
	}

	userID := c.GetUint(middleware.UserIDKey)
	current, err := h.profile.Get(userID)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		log.Println("ambil profil sebelum upload foto gagal:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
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
		case errors.Is(err, service.ErrImageTooLarge):
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": err.Error()})
		case errors.Is(err, service.ErrInvalidImage):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			log.Println("proses foto profil gagal:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memproses gambar"})
		}
		return
	}

	photoURL := fmt.Sprintf("%s/media/%s", h.publicBaseURL, stored.FileName)

	res, err := h.profile.Update(userID, dto.UpdateProfileRequest{
		PhotoURL: &photoURL,
	})
	if err != nil {
		h.images.Delete(stored.FileName)
		switch {
		case errors.Is(err, service.ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, service.ErrInvalidProfile):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			log.Println("upload foto profil gagal:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
		}
		return
	}

	// Hapus file foto profil lama kalau berasal dari server ini.
	if oldName := extractLocalMediaName(current.PhotoURL, h.publicBaseURL); oldName != "" && oldName != stored.FileName {
		h.images.Delete(oldName)
	}

	c.JSON(http.StatusOK, gin.H{"data": res})
}

func extractLocalMediaName(photoURL, publicBaseURL string) string {
	prefix := publicBaseURL + "/media/"
	if !strings.HasPrefix(photoURL, prefix) {
		return ""
	}
	name := strings.TrimPrefix(photoURL, prefix)
	if !service.ValidName(name) {
		return ""
	}
	return name
}
