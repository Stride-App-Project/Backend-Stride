package util

import "math"

// Perkiraan kalori yang terbakar per kilogram berat badan per kilometer, menurut jenis aktivitas.
// Ini angka pendekatan sederhana (bukan pengukuran medis), mudah disesuaikan di sini.
var caloriesPerKgPerKm = map[string]float64{
	"run":   1.0,
	"walk":  0.5,
	"cycle": 0.4,
}

// EstimateCalories = berat badan (kg) x jarak (km) x faktor jenis aktivitas.
// Hasilnya belum dibulatkan, supaya penjumlahan banyak aktivitas tidak menumpuk selisih pembulatan.
// Mengembalikan 0 kalau berat badan atau jarak tidak valid, atau jenis aktivitas tidak dikenal.
func EstimateCalories(weightKg, distanceM float64, activityType string) float64 {
	if weightKg <= 0 || distanceM <= 0 {
		return 0
	}
	factor, ok := caloriesPerKgPerKm[activityType]
	if !ok {
		return 0
	}
	return weightKg * (distanceM / 1000) * factor
}

// RoundKcal membulatkan ke kalori bulat terdekat.
func RoundKcal(kcal float64) int {
	return int(math.Round(kcal))
}
