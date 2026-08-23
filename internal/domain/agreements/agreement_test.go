package agreements

import (
	"github.com/wyw14/cry-095/internal/domain/shared"
	"testing"
	"time"
)

func terms(t *testing.T) Term {
	t.Helper()
	slot, _ := shared.NewTimeRange(time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC), time.Date(2026, 9, 1, 14, 0, 0, 0, time.UTC))
	fee, _ := shared.NewMoney(500000, "CNY")
	return Term{Fee: fee, Slot: slot, Duration: 90 * time.Minute}
}
func TestAgreementRequiresBothSignaturesAndResetsOnChange(t *testing.T) {
	a, err := NewAgreement("a", "r", "venue", "band", terms(t))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if err = a.Sign("venue", Signature{Digest: "one", Method: "local"}, now); err != nil {
		t.Fatal(err)
	}
	if a.Status == Confirmed {
		t.Fatal("one signature confirmed agreement")
	}
	if err = a.Sign("band", Signature{Digest: "two", Method: "local"}, now); err != nil {
		t.Fatal(err)
	}
	if a.Status != Confirmed {
		t.Fatalf("status=%s", a.Status)
	}
	changed := terms(t)
	changed.Fee.Cents += 10000
	if err = a.ProposeChange("venue", changed); err != nil {
		t.Fatal(err)
	}
	if a.Status != Negotiating || len(a.Signatures) != 0 || a.Version != 2 {
		t.Fatalf("changed terms did not require reconfirmation: %+v", a)
	}
}
func TestNegotiationInvalidatesPriorSignature(t *testing.T) {
	a, _ := NewAgreement("a", "r", "venue", "band", terms(t))
	_ = a.Sign("venue", Signature{Digest: "one"}, time.Now())
	changed := terms(t)
	changed.Duration = 2 * time.Hour
	if err := a.ProposeChange("band", changed); err != nil {
		t.Fatal(err)
	}
	if len(a.Signatures) != 0 || a.Status != Negotiating || a.Version != 2 {
		t.Fatalf("unexpected agreement: %+v", a)
	}
}
