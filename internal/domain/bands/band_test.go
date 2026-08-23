package bands

import (
	"testing"
	"time"
)

func TestMediaVisibilityUsesExplicitAuthorization(t *testing.T) {
	b, _ := NewBand("band", "Night Signals", "owner", time.Now())
	b.Media = []Media{{ID: "public", Key: "p", Visibility: Public}, {ID: "member", Key: "m", Visibility: MembersOnly}, {ID: "deal", Key: "d", Visibility: Negotiation}}
	if got := len(b.VisibleMedia("stranger", false)); got != 1 {
		t.Fatalf("public got %d", got)
	}
	if got := len(b.VisibleMedia("stranger", true)); got != 2 {
		t.Fatalf("confirmed got %d", got)
	}
	if got := len(b.VisibleMedia("owner", false)); got != 2 {
		t.Fatalf("owner got %d", got)
	}
}
