package service

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png" // mendaftarkan format PNG untuk image.Decode
	"io"
	"os"
	"path/filepath"
	"regexp"

	"github.com/disintegration/imaging"
	_ "golang.org/x/image/webp" // mendaftarkan format WebP untuk image.Decode
)

const (
	maxImageBytes   = 5 << 20    // 5 MB per file
	maxImageDim     = 1600       // sisi terpanjang setelah diperkecil (piksel)
	maxSourcePixels = 40_000_000 // tolak gambar raksasa sebelum dibuka penuh (cegah memori habis)
	jpegQuality     = 85
)

var (
	ErrInvalidImage  = errors.New("file bukan gambar yang valid (hanya JPEG, PNG, atau WebP)")
	ErrImageTooLarge = errors.New("gambar terlalu besar: maksimal 5 MB dan 40 megapiksel")
)

var allowedFormats = map[string]bool{"jpeg": true, "png": true, "webp": true}

// Nama file yang kita buat selalu 32 huruf hex + .jpg. Pola ini juga dipakai untuk menolak nama aneh.
var storedNameRE = regexp.MustCompile(`^[a-f0-9]{32}\.jpg$`)

// StoredImage = hasil gambar yang sudah diproses dan disimpan.
type StoredImage struct {
	FileName string
	Width    int
	Height   int
}

// ImageService memproses dan menyimpan gambar di disk.
type ImageService struct {
	dir string
}

func NewImageService(dir string) (*ImageService, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &ImageService{dir: dir}, nil
}

// Path mengembalikan lokasi file di disk.
func (s *ImageService) Path(fileName string) string {
	return filepath.Join(s.dir, fileName)
}

// ValidName: apakah nama file sesuai pola yang kita buat sendiri.
func ValidName(fileName string) bool {
	return storedNameRE.MatchString(fileName)
}

// Process memvalidasi, memutar sesuai arah foto (EXIF), memperkecil, lalu menyimpan ulang sebagai JPEG.
//
// Menyimpan ulang sebagai JPEG membuang semua metadata, termasuk koordinat GPS di dalam foto HP.
// Itu penting karena foto bisa membocorkan lokasi rumah pengguna.
func (s *ImageService) Process(r io.Reader) (*StoredImage, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxImageBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxImageBytes {
		return nil, ErrImageTooLarge
	}

	// Periksa format dan ukuran dari header dulu, sebelum gambar dibuka penuh.
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || !allowedFormats[format] {
		return nil, ErrInvalidImage
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > maxSourcePixels {
		return nil, ErrImageTooLarge
	}

	img, err := imaging.Decode(bytes.NewReader(data), imaging.AutoOrientation(true))
	if err != nil {
		return nil, ErrInvalidImage
	}

	if b := img.Bounds(); b.Dx() > maxImageDim || b.Dy() > maxImageDim {
		img = imaging.Fit(img, maxImageDim, maxImageDim, imaging.Lanczos)
	}

	// JPEG tidak mengenal transparan, jadi PNG dan WebP dilatakkan di atas latar putih.
	if format != "jpeg" {
		b := img.Bounds()
		bg := imaging.New(b.Dx(), b.Dy(), color.White)
		img = imaging.Overlay(bg, img, image.Pt(0, 0), 1.0)
	}

	name, err := randomName()
	if err != nil {
		return nil, err
	}
	path := s.Path(name)

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return nil, err
	}
	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: jpegQuality}); err != nil {
		f.Close()
		os.Remove(path)
		return nil, err
	}
	if err := f.Close(); err != nil {
		os.Remove(path)
		return nil, err
	}

	b := img.Bounds()
	return &StoredImage{FileName: name, Width: b.Dx(), Height: b.Dy()}, nil
}

// Delete menghapus file gambar. Nama yang tidak sesuai pola diabaikan (mencegah penghapusan file lain),
// dan file yang memang sudah tidak ada bukan error.
func (s *ImageService) Delete(fileName string) {
	if !ValidName(fileName) {
		return
	}
	_ = os.Remove(s.Path(fileName))
}

func randomName() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf) + ".jpg", nil
}
