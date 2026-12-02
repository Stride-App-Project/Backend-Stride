package util

import (
	"math"
	"testing"
)

func TestHaversineM(t *testing.T) {
	// 1 derajat lintang kira-kira 111,19 km
	got := HaversineM(0, 0, 1, 0)
	want := 111195.0
	if math.Abs(got-want) > 200 {
		t.Errorf("HaversineM = %v, want sekitar %v", got, want)
	}
}

func TestHaversineM_TitikSama(t *testing.T) {
	if got := HaversineM(-7.79, 110.36, -7.79, 110.36); got != 0 {
		t.Errorf("jarak titik yang sama harus 0, dapat %v", got)
	}
}

func TestPaceSecPerKm(t *testing.T) {
	// 5 km dalam 30 menit = 6 menit/km = 360 detik/km
	if got := PaceSecPerKm(5000, 1800); got != 360 {
		t.Errorf("PaceSecPerKm = %d, want 360", got)
	}
	if got := PaceSecPerKm(0, 1800); got != 0 {
		t.Errorf("jarak 0 harus menghasilkan pace 0, dapat %d", got)
	}
}
