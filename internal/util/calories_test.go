package util

import "testing"

func TestEstimateCalories(t *testing.T) {
	cases := []struct {
		name     string
		weight   float64
		distance float64
		typ      string
		want     float64
	}{
		{"lari 5 km, 60 kg", 60, 5000, "run", 300},
		{"jalan 5 km, 60 kg", 60, 5000, "walk", 150},
		{"sepeda 10 km, 60 kg", 60, 10000, "cycle", 240},
		{"berat belum diisi", 0, 5000, "run", 0},
		{"jarak nol", 60, 0, "run", 0},
		{"jenis tidak dikenal", 60, 5000, "swim", 0},
	}
	for _, c := range cases {
		if got := EstimateCalories(c.weight, c.distance, c.typ); got != c.want {
			t.Errorf("%s: EstimateCalories = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestRoundKcal(t *testing.T) {
	if got := RoundKcal(299.4); got != 299 {
		t.Errorf("RoundKcal(299.4) = %d, want 299", got)
	}
	if got := RoundKcal(299.5); got != 300 {
		t.Errorf("RoundKcal(299.5) = %d, want 300", got)
	}
}
