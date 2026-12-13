package dto

// Ringkasan satu hari (dipakai untuk grafik batang).
type DaySummary struct {
	Date       string  `json:"date"` // YYYY-MM-DD, sesuai zona waktu yang diminta
	DistanceM  float64 `json:"distance_m"`
	DurationS  int64   `json:"duration_s"`
	Activities int64   `json:"activities"`
	Calories   *int    `json:"calories,omitempty"` // hanya kalau berat badan sudah diisi
}

type SummaryTotals struct {
	DistanceM     float64 `json:"distance_m"`
	DurationS     int64   `json:"duration_s"`
	Activities    int64   `json:"activities"`
	AvgPaceSPerKm int     `json:"avg_pace_s_per_km"`
	Calories      *int    `json:"calories,omitempty"` // hanya kalau berat badan sudah diisi
}

// Progres target mingguan. Hanya muncul untuk period=week dan kalau user sudah mengisi target.
type TargetProgress struct {
	TargetKm float64 `json:"target_km"`
	DoneKm   float64 `json:"done_km"`
	Percent  float64 `json:"percent"` // bisa lebih dari 100
}

type SummaryResponse struct {
	Period            string          `json:"period"` // week | month
	From              string          `json:"from"`   // hari pertama (YYYY-MM-DD)
	To                string          `json:"to"`     // hari terakhir (YYYY-MM-DD), ikut dihitung
	Timezone          string          `json:"timezone"`
	CaloriesAvailable bool            `json:"calories_available"` // false = berat badan belum diisi di profil
	Totals            SummaryTotals   `json:"totals"`
	Days              []DaySummary    `json:"days"` // satu entri per hari, hari tanpa aktivitas bernilai 0
	Target            *TargetProgress `json:"target,omitempty"`
}
