package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/service"
)

// MediaHandler menyajikan file gambar. Alamatnya tidak butuh login supaya komponen gambar
// di aplikasi bisa memuatnya langsung. Keamanannya ada di nama file yang acak (128 bit) dan
// tidak bisa ditebak, jadi hanya orang yang menerima alamatnya lewat API yang bisa membukanya.
type MediaHandler struct {
	images *service.ImageService
}

func NewMediaHandler(images *service.ImageService) *MediaHandler {
	return &MediaHandler{images: images}
}

// GET /media/:name
func (h *MediaHandler) Serve(c *gin.Context) {
	name := c.Param("name")
	if !service.ValidName(name) {
		c.Status(http.StatusNotFound)
		return
	}

	// Nama file tidak pernah berubah isinya, jadi aman di-cache lama.
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.Header("X-Content-Type-Options", "nosniff")
	c.File(h.images.Path(name))
}
