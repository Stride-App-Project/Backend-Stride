package dto

type LeaderboardEntry struct {
	Rank       int           `json:"rank"`
	User       ActivityOwner `json:"user"`
	DistanceM  float64       `json:"distance_m"`
	DurationS  int64         `json:"duration_s"`
	Activities int64         `json:"activities"`
	IsMe       bool          `json:"is_me"`
}

type LeaderboardResponse struct {
	Period       string             `json:"period"`   // week | month
	From         string             `json:"from"`     // hari pertama (YYYY-MM-DD)
	To           string             `json:"to"`       // hari terakhir (YYYY-MM-DD), ikut dihitung
	Timezone     string             `json:"timezone"`
	Metric       string             `json:"metric"`   // distance | duration | count
	Type         string             `json:"type,omitempty"`
	Participants int                `json:"participants"`
	Entries      []LeaderboardEntry `json:"entries"`
	Me           *LeaderboardEntry  `json:"me"` // posisi kamu, selalu ada walaupun di luar batas limit
}
