package handler

import (
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/middleware"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/service"
)

// Batas ukuran seluruh request upload: 4 gambar x 5 MB, ditambah sedikit ruang untuk field teks.
const maxUploadRequestBytes = 22 << 20

type PostHandler struct {
	posts *service.PostService
}

func NewPostHandler(posts *service.PostService) *PostHandler {
	return &PostHandler{posts: posts}
}

// POST /posts  (multipart/form-data)
// Field: images (1-4 file, wajib), caption (opsional), visibility (opsional: public, followers, private)
func (h *PostHandler) Create(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadRequestBytes)

	form, err := c.MultipartForm()
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) || strings.Contains(err.Error(), "request body too large") {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "ukuran upload terlalu besar: maksimal 4 gambar, masing-masing 5 MB"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "kirim sebagai multipart/form-data dengan field images"})
		return
	}
	defer form.RemoveAll()

	headers := form.File["images"]
	if len(headers) > 4 {
		c.JSON(http.StatusBadRequest, gin.H{"error": service.ErrTooManyImages.Error()})
		return
	}

	files := make([]io.Reader, 0, len(headers))
	for _, fh := range headers {
		f, err := fh.Open()
		if err != nil {
			log.Println("buka file upload gagal:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
			return
		}
		defer f.Close()
		files = append(files, f)
	}

	userID := c.GetUint(middleware.UserIDKey)
	res, err := h.posts.Create(userID, c.PostForm("caption"), c.PostForm("visibility"), files)
	if err != nil {
		respondPostError(c, err, "buat post gagal")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": res})
}

// GET /posts/:id
func (h *PostHandler) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	viewerID := c.GetUint(middleware.UserIDKey)

	res, err := h.posts.Get(viewerID, id)
	if err != nil {
		respondPostError(c, err, "ambil post gagal")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

// DELETE /posts/:id
func (h *PostHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	userID := c.GetUint(middleware.UserIDKey)

	if err := h.posts.Delete(userID, id); err != nil {
		respondPostError(c, err, "hapus post gagal")
		return
	}
	c.Status(http.StatusNoContent)
}

// GET /users/:id/posts  (post seseorang yang boleh dilihat user yang login)
func (h *PostHandler) UserPosts(c *gin.Context) {
	ownerID, ok := parseID(c)
	if !ok {
		return
	}
	page, limit := parsePage(c)
	viewerID := c.GetUint(middleware.UserIDKey)

	items, err := h.posts.UserPosts(viewerID, ownerID, page, limit)
	if err != nil {
		respondPostError(c, err, "ambil post user gagal")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "page": page, "limit": limit})
}

func respondPostError(c *gin.Context, err error, logMsg string) {
	switch {
	case errors.Is(err, service.ErrPostNotFound), errors.Is(err, service.ErrUserNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrImageTooLarge):
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrNoImages),
		errors.Is(err, service.ErrTooManyImages),
		errors.Is(err, service.ErrCaptionTooLong),
		errors.Is(err, service.ErrInvalidVisibility),
		errors.Is(err, service.ErrInvalidImage):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Println(logMsg+":", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
	}
}
