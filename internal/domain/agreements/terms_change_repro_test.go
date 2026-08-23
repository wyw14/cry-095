package agreements

import (
	"github.com/wyw14/cry-095/internal/domain/shared"
	"testing"
	"time"
)

func TestTermsChangeRequiresFreshSignatures(t *testing.T) {
	now := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	slot, _ := shared.NewTimeRange(now.Add(time.Hour), now.Add(2*time.Hour))
	fee, _ := shared.NewMoney(10000, "CNY")
	a, _ := NewAgreement("a", "r", "venue", "band", Term{Fee: fee, Slot: slot})
	_ = a.Sign("venue", Signature{Digest: "v"}, now)
	_ = a.Sign("band", Signature{Digest: "b"}, now)
	newFee, _ := shared.NewMoney(12000, "CNY")
	if err := a.ProposeChange("venue", Term{Fee: newFee, Slot: slot}); err != nil {
		t.Fatal(err)
	}
	if len(a.Signatures) != 0 || a.Status == Confirmed {
		t.Fatalf("old signatures survived terms change: status=%s signatures=%d", a.Status, len(a.Signatures))
	}
}
