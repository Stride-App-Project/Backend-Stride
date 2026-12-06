package service

import (
	"testing"
	"time"
)

var wib = time.FixedZone("WIB", 7*60*60)

func TestPeriodRange_Week(t *testing.T) {
	// 25 Nov 2026 hari Rabu -> minggu Senin 23 Nov sampai Minggu 29 Nov (end eksklusif = 30 Nov)
	ref := time.Date(2026, 11, 25, 0, 0, 0, 0, wib)
	start, end, err := periodRange("week", ref)
	if err != nil {
		t.Fatal(err)
	}
	if got := start.Format("2006-01-02"); got != "2026-11-23" {
		t.Errorf("start = %s, want 2026-11-23", got)
	}
	if got := end.Format("2006-01-02"); got != "2026-11-30" {
		t.Errorf("end = %s, want 2026-11-30", got)
	}
}

func TestPeriodRange_WeekOnSunday(t *testing.T) {
	// Minggu 29 Nov masih termasuk minggu yang dimulai Senin 23 Nov
	ref := time.Date(2026, 11, 29, 0, 0, 0, 0, wib)
	start, _, err := periodRange("week", ref)
	if err != nil {
		t.Fatal(err)
	}
	if got := start.Format("2006-01-02"); got != "2026-11-23" {
		t.Errorf("start = %s, want 2026-11-23", got)
	}
}

func TestPeriodRange_Month(t *testing.T) {
	ref := time.Date(2026, 12, 6, 0, 0, 0, 0, wib)
	start, end, err := periodRange("month", ref)
	if err != nil {
		t.Fatal(err)
	}
	if got := start.Format("2006-01-02"); got != "2026-12-01" {
		t.Errorf("start = %s, want 2026-12-01", got)
	}
	if got := end.Format("2006-01-02"); got != "2027-01-01" {
		t.Errorf("end = %s, want 2027-01-01", got)
	}
}

func TestPeriodRange_Invalid(t *testing.T) {
	ref := time.Date(2026, 12, 6, 0, 0, 0, 0, wib)
	if _, _, err := periodRange("year", ref); err != ErrInvalidPeriod {
		t.Errorf("err = %v, want ErrInvalidPeriod", err)
	}
}
