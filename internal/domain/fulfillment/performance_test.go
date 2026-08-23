package fulfillment

import (
	"github.com/wyw14/cry-095/internal/domain/shared"
	"testing"
	"time"
)

func TestPerformanceNeedsBothCheckinsAndFeeConfirmations(t *testing.T) {
	fee, _ := shared.NewMoney(80000, "CNY")
	p, _ := New("p", "a", "venue", "band", fee)
	now := time.Now()
	if err := p.CheckInParty("venue", "desk-photo", now); err != nil {
		t.Fatal(err)
	}
	if err := p.Complete("venue", now); err == nil {
		t.Fatal("completed before band check-in")
	}
	_ = p.CheckInParty("band", "stage-photo", now)
	if err := p.Complete("band", now); err != nil {
		t.Fatal(err)
	}
	_ = p.ConfirmFee("venue")
	if p.State != FeeConfirmed {
		t.Fatalf("state=%s", p.State)
	}
	_ = p.ConfirmFee("band")
	if p.State != Settled {
		t.Fatalf("state=%s", p.State)
	}
}
func TestDisputePreservesPerformanceEvidence(t *testing.T) {
	fee, _ := shared.NewMoney(80000, "CNY")
	p, _ := New("p", "a", "venue", "band", fee)
	now := time.Now()
	_ = p.CheckInParty("venue", "v", now)
	_ = p.CheckInParty("band", "b", now)
	_ = p.Complete("band", now)
	if err := p.OpenDispute("venue", "d1", "soundcheck exceeded", now); err != nil {
		t.Fatal(err)
	}
	if len(p.CheckIns) != 2 || p.CompletedAt == nil || len(p.Disputes) != 1 {
		t.Fatal("opening dispute removed fulfillment evidence")
	}
}
