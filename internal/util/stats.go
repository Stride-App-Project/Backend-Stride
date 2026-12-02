package util

import (
	"math"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
)

const earthRadiusM = 6371000.0

// HaversineM menghitung jarak (meter) antara dua koordinat di permukaan bumi.
func HaversineM(lat1, lng1, lat2, lng2 float64) float64 {
	toRad := func(deg float64) float64 { return deg * math.Pi / 180 }

	dLat := toRad(lat2 - lat1)
	dLng := toRad(lng2 - lng1)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*math.Sin(dLng/2)*math.Sin(dLng/2)

	return 2 * earthRadiusM * math.Asin(math.Sqrt(a))
}

// RouteDistanceM menjumlahkan jarak antar titik yang berurutan.
func RouteDistanceM(points []model.RoutePoint) float64 {
	total := 0.0
	for i := 1; i < len(points); i++ {
		total += HaversineM(points[i-1].Lat, points[i-1].Lng, points[i].Lat, points[i].Lng)
	}
	return total
}

// PaceSecPerKm = detik per kilometer. Mengembalikan 0 kalau jarak 0.
func PaceSecPerKm(distanceM float64, durationS int) int {
	if distanceM <= 0 || durationS <= 0 {
		return 0
	}
	return int(math.Round(float64(durationS) / (distanceM / 1000)))
}
