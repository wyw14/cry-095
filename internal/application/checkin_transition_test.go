package application

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-095/internal/domain/fulfillment"
)

type checkInPerformanceRepository struct{ value fulfillment.Performance }

func (r *checkInPerformanceRepository) Get(context.Context, string) (fulfillment.Performance, error) {
	return r.value, nil
}
func (r *checkInPerformanceRepository) Save(_ context.Context, value fulfillment.Performance, _ int64) error {
	r.value = value
	return nil
}

func TestBothCheckInsAdvancePerformance(t *testing.T) {
	now := time.Date(2026, 1, 1, 18, 0, 0, 0, time.UTC)
	repository := &checkInPerformanceRepository{value: fulfillment.Performance{ID: "performance", AgreementID: "agreement", VenueID: "venue", BandID: "band", State: fulfillment.Preparing, CheckIns: map[string]fulfillment.CheckIn{}, FeeConfirmedBy: map[string]bool{}, Version: 1}}
	service := NewCompletePerformance(nil, repository, nil, nil, func() time.Time { return now })
	if _, err := service.CheckIn(context.Background(), "performance", "venue", "front-desk-photo"); err != nil {
		t.Fatal(err)
	}
	result, err := service.CheckIn(context.Background(), "performance", "band", "stage-photo")
	if err != nil {
		t.Fatal(err)
	}
	if result.State != fulfillment.CheckedIn || repository.value.State != fulfillment.CheckedIn {
		t.Fatalf("state did not advance after both check-ins: result=%s stored=%s", result.State, repository.value.State)
	}
	if len(result.CheckIns) != 2 || len(repository.value.CheckIns) != 2 {
		t.Fatalf("check-in evidence was not preserved: result=%d stored=%d", len(result.CheckIns), len(repository.value.CheckIns))
	}
}
