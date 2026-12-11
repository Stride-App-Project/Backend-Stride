package service

import (
	"testing"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/repository"
)

func TestBuildEntries_TiesShareRank(t *testing.T) {
	rows := []repository.LeaderRow{
		{UserID: 1, Name: "A", DistanceM: 5000},
		{UserID: 2, Name: "B", DistanceM: 5000},
		{UserID: 3, Name: "C", DistanceM: 3000},
		{UserID: 4, Name: "D", DistanceM: 0},
	}

	entries, me := buildEntries(rows, "distance", 3)

	wantRanks := []int{1, 1, 3, 4}
	for i, want := range wantRanks {
		if entries[i].Rank != want {
			t.Errorf("entries[%d].Rank = %d, want %d", i, entries[i].Rank, want)
		}
	}
	if me == nil || me.User.ID != 3 || me.Rank != 3 {
		t.Errorf("me = %+v, want user 3 dengan rank 3", me)
	}
	if !entries[2].IsMe || entries[0].IsMe {
		t.Error("IsMe salah ditandai")
	}
}

func TestBuildEntries_CountMetric(t *testing.T) {
	rows := []repository.LeaderRow{
		{UserID: 1, DistanceM: 1000, ActivityCount: 4},
		{UserID: 2, DistanceM: 9000, ActivityCount: 4},
		{UserID: 3, DistanceM: 500, ActivityCount: 1},
	}

	entries, _ := buildEntries(rows, "count", 1)

	// Jumlah aktivitas sama (4 dan 4) -> peringkat sama
	if entries[0].Rank != 1 || entries[1].Rank != 1 || entries[2].Rank != 3 {
		t.Errorf("ranks = %d, %d, %d; want 1, 1, 3", entries[0].Rank, entries[1].Rank, entries[2].Rank)
	}
}

func TestBuildEntries_Empty(t *testing.T) {
	entries, me := buildEntries(nil, "distance", 1)
	if len(entries) != 0 || me != nil {
		t.Errorf("entries = %v, me = %v; want kosong dan nil", entries, me)
	}
}
