package dto

// Ringkasan user untuk hasil pencarian dan daftar pengikut. Email sengaja tidak ditampilkan.
type UserSummary struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	PhotoURL    string `json:"photo_url"`
	IsFollowing bool   `json:"is_following"` // apakah user yang sedang login mengikuti dia
}

// Profil yang boleh dilihat user lain.
type PublicProfile struct {
	ID             uint   `json:"id"`
	Name           string `json:"name"`
	PhotoURL       string `json:"photo_url"`
	FollowersCount int64  `json:"followers_count"`
	FollowingCount int64  `json:"following_count"`
	IsFollowing    bool   `json:"is_following"`
	IsSelf         bool   `json:"is_self"`
}
