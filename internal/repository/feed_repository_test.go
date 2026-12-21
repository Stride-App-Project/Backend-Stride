package repository

import (
	"strings"
	"testing"
)

func TestFeedQuery_Branches(t *testing.T) {
	cases := []struct {
		kind         string
		wantBranches int
		wantActivity bool
		wantPost     bool
	}{
		{"", 2, true, true},
		{"activity", 1, true, false},
		{"post", 1, false, true},
	}

	for _, c := range cases {
		query, branches := feedQuery(c.kind)

		if branches != c.wantBranches {
			t.Errorf("kind %q: branches = %d, want %d", c.kind, branches, c.wantBranches)
		}
		if got := strings.Contains(query, "FROM activities"); got != c.wantActivity {
			t.Errorf("kind %q: memuat activities = %v, want %v", c.kind, got, c.wantActivity)
		}
		if got := strings.Contains(query, "FROM posts"); got != c.wantPost {
			t.Errorf("kind %q: memuat posts = %v, want %v", c.kind, got, c.wantPost)
		}
		if got := strings.Contains(query, "UNION ALL"); got != (c.wantBranches == 2) {
			t.Errorf("kind %q: memuat UNION ALL = %v", c.kind, got)
		}
		if !strings.Contains(query, "LIMIT ? OFFSET ?") {
			t.Errorf("kind %q: query tidak memuat LIMIT dan OFFSET", c.kind)
		}
	}
}

func TestFeedQuery_PlaceholderCount(t *testing.T) {
	// Tiap cabang butuh 3 argumen, ditambah LIMIT dan OFFSET.
	for _, kind := range []string{"", "activity", "post"} {
		query, branches := feedQuery(kind)
		if got, want := strings.Count(query, "?"), branches*3+2; got != want {
			t.Errorf("kind %q: jumlah ? = %d, want %d", kind, got, want)
		}
	}
}
