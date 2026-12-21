package service

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"strings"
	"testing"
)

func newTestImageService(t *testing.T) *ImageService {
	t.Helper()
	s, err := NewImageService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestProcess_ResizesLargeImage(t *testing.T) {
	s := newTestImageService(t)

	got, err := s.Process(bytes.NewReader(pngBytes(t, 3200, 1600)))
	if err != nil {
		t.Fatal(err)
	}
	if got.Width != 1600 || got.Height != 800 {
		t.Errorf("ukuran = %dx%d, want 1600x800", got.Width, got.Height)
	}
	if !ValidName(got.FileName) {
		t.Errorf("nama file %q tidak sesuai pola", got.FileName)
	}

	// File harus benar-benar JPEG yang bisa dibuka
	f, err := os.Open(s.Path(got.FileName))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := jpeg.Decode(f); err != nil {
		t.Errorf("hasil bukan JPEG yang valid: %v", err)
	}
}

func TestProcess_KeepsSmallImage(t *testing.T) {
	s := newTestImageService(t)

	got, err := s.Process(bytes.NewReader(pngBytes(t, 800, 600)))
	if err != nil {
		t.Fatal(err)
	}
	if got.Width != 800 || got.Height != 600 {
		t.Errorf("ukuran = %dx%d, want 800x600", got.Width, got.Height)
	}
}

func TestProcess_RejectsNonImage(t *testing.T) {
	s := newTestImageService(t)

	if _, err := s.Process(strings.NewReader("ini bukan gambar")); err != ErrInvalidImage {
		t.Errorf("err = %v, want ErrInvalidImage", err)
	}
}

func TestProcess_RejectsTooLargeFile(t *testing.T) {
	s := newTestImageService(t)

	big := bytes.Repeat([]byte("a"), maxImageBytes+10)
	if _, err := s.Process(bytes.NewReader(big)); err != ErrImageTooLarge {
		t.Errorf("err = %v, want ErrImageTooLarge", err)
	}
}

func TestDelete_IgnoresUnexpectedNames(t *testing.T) {
	s := newTestImageService(t)

	// Tidak boleh panik dan tidak boleh menyentuh file di luar folder upload
	s.Delete("../../etc/passwd")
	s.Delete("")
	s.Delete("bukan-nama-kita.jpg")
}

func TestValidName(t *testing.T) {
	cases := map[string]bool{
		"0123456789abcdef0123456789abcdef.jpg": true,
		"0123456789ABCDEF0123456789ABCDEF.jpg": false, // huruf besar bukan pola kita
		"../0123456789abcdef0123456789abcdef.jpg": false,
		"abc.jpg": false,
		"0123456789abcdef0123456789abcdef.png": false,
	}
	for name, want := range cases {
		if got := ValidName(name); got != want {
			t.Errorf("ValidName(%q) = %v, want %v", name, got, want)
		}
	}
}
