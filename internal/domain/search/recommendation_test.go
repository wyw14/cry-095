package search

import "testing"

func TestRecommendExplainsRanking(t *testing.T) {
	got := Recommend("jazz", []Candidate{{BandID: "far", Genres: []string{"jazz"}, Reputation: 90, DistanceTier: 3, Available: true, EquipmentFit: 1}, {BandID: "near", Genres: []string{"folk"}, Reputation: 80, DistanceTier: 1, Available: true, EquipmentFit: 3}, {BandID: "busy", Genres: []string{"jazz"}, Reputation: 100, Available: false}})
	if len(got) != 2 {
		t.Fatalf("got %d", len(got))
	}
	if got[0].BandID != "far" {
		t.Fatalf("ranking=%+v", got)
	}
	if len(got[0].Reasons) < 2 {
		t.Fatal("missing explanation")
	}
}
