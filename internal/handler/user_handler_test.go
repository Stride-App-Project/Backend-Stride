package handler

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestNewUserHandler_TrimsPublicBaseURL(t *testing.T) {
	h := NewUserHandler(nil, nil, "  https://api.example.com/// ")
	if got, want := h.publicBaseURL, "https://api.example.com"; got != want {
		t.Errorf("publicBaseURL = %q, want %q", got, want)
	}
}

func TestExtractLocalMediaName(t *testing.T) {
	const base = "https://api.example.com"
	const validFile = "0123456789abcdef0123456789abcdef.jpg"

	cases := []struct {
		name     string
		photoURL string
		want     string
	}{
		{"valid local media", base + "/media/" + validFile, validFile},
		{"external url", "https://lh3.googleusercontent.com/media/" + validFile, ""},
		{"empty url", "", ""},
		{"invalid filename", base + "/media/avatar.png", ""},
		{"path traversal", base + "/media/../" + validFile, ""},
		{"extra segment", base + "/media/" + validFile + "/thumb", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := extractLocalMediaName(tc.photoURL, base); got != tc.want {
				t.Errorf("extractLocalMediaName(%q) = %q, want %q", tc.photoURL, got, tc.want)
			}
		})
	}
}

func TestUploadPhoto_InvalidPublicBaseURL(t *testing.T) {
	h := NewUserHandler(nil, nil, "localhost:8080")
	r := gin.New()
	r.POST("/me/photo", h.UploadPhoto)

	req := httptest.NewRequest(http.MethodPost, "/me/photo", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d (body: %s)", w.Code, http.StatusInternalServerError, w.Body.String())
	}
}

func TestUploadPhoto_MissingPhotoField(t *testing.T) {
	h := NewUserHandler(nil, nil, "http://localhost:8080")
	r := gin.New()
	r.POST("/me/photo", h.UploadPhoto)

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("other", "value")
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/me/photo", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d (body: %s)", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestUploadPhoto_BodyTooLarge(t *testing.T) {
	h := NewUserHandler(nil, nil, "http://localhost:8080")
	r := gin.New()
	r.POST("/me/photo", h.UploadPhoto)

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("photo", "big.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(bytes.Repeat([]byte("a"), maxProfilePhotoRequestBytes+1024)); err != nil {
		t.Fatal(err)
	}
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/me/photo", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("status = %d, want %d (body: %s)", w.Code, http.StatusRequestEntityTooLarge, w.Body.String())
	}
}
