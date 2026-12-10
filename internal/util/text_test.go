package util

import "testing"

func TestEscapeLike(t *testing.T) {
	cases := map[string]string{
		"rina":   "rina",
		"50%":    `50\%`,
		"a_b":    `a\_b`,
		`a\b`:    `a\\b`,
		"100%_x": `100\%\_x`,
	}
	for in, want := range cases {
		if got := EscapeLike(in); got != want {
			t.Errorf("EscapeLike(%q) = %q, want %q", in, got, want)
		}
	}
}
