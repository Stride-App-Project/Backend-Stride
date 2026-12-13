package service

import "testing"

func TestTruncate(t *testing.T) {
	cases := []struct {
		in   string
		n    int
		want string
	}{
		{"halo", 10, "halo"},
		{"halo dunia", 4, "halo"},
		{"", 5, ""},
		{"mantap 💪💪💪", 8, "mantap 💪"}, // emoji dihitung satu karakter, tidak terpotong
		{"larí pagí", 4, "larí"},
	}
	for _, c := range cases {
		if got := truncate(c.in, c.n); got != c.want {
			t.Errorf("truncate(%q, %d) = %q, want %q", c.in, c.n, got, c.want)
		}
	}
}
