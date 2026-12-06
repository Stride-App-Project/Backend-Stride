package dto

// Total keseluruhan semua aktivitas milik user.
type Totals struct {
	DistanceM  float64 `json:"distance_m"`
	DurationS  int64   `json:"duration_s"`
	Activities int64   `json:"activities"`
}

type ProfileResponse struct {
	ID             uint    `json:"id"`
	Name           string  `json:"name"`
	Email          string  `json:"email"`
	PhotoURL       string  `json:"photo_url"`
	WeightKg       float64 `json:"weight_kg"`
	WeeklyTargetKm float64 `json:"weekly_target_km"`
	Totals         Totals  `json:"totals"`
}

// Semua field opsional. Yang tidak dikirim tidak diubah.
type UpdateProfileRequest struct {
	Name           *string  `json:"name" binding:"omitempty,min=2,max=100"`
	PhotoURL       *string  `json:"photo_url" binding:"omitempty,max=255"` // kirim "" untuk menghapus foto
	WeightKg       *float64 `json:"weight_kg" binding:"omitempty,gt=0,lte=500"`
	WeeklyTargetKm *float64 `json:"weekly_target_km" binding:"omitempty,gte=0,lte=1000"`
}
