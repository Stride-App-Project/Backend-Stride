package service

import "testing"

func TestFeed_RejectsInvalidKind(t *testing.T) {
	// Validasi terjadi sebelum database disentuh, jadi dependensinya boleh nil.
	s := NewFeedService(nil, nil, nil, nil, nil)

	if _, err := s.Feed(1, "video", 1, 20); err != ErrInvalidKind {
		t.Errorf("err = %v, want ErrInvalidKind", err)
	}
}
