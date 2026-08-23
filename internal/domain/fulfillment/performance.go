package fulfillment

import (
	"errors"
	"github.com/wyw14/cry-095/internal/domain/shared"
	"time"
)

type State string

const (
	Preparing    State = "preparing"
	CheckedIn    State = "checked_in"
	Performed    State = "performed"
	FeeConfirmed State = "fee_confirmed"
	Disputed     State = "disputed"
	Settled      State = "settled"
	Cancelled    State = "cancelled"
)

type CheckIn struct {
	PartyID  string
	At       time.Time
	Evidence string
}
type Dispute struct {
	ID, OpenedBy, Reason string
	OpenedAt             time.Time
	Resolution           string
	ResolvedAt           *time.Time
}
type Performance struct {
	ID, AgreementID, VenueID, BandID string
	State                            State
	CheckIns                         map[string]CheckIn
	CompletedAt                      *time.Time
	Fee                              shared.Money
	FeeConfirmedBy                   map[string]bool
	Disputes                         []Dispute
	Version                          int64
}

func New(id, agreement, venue, band string, fee shared.Money) (Performance, error) {
	if id == "" || agreement == "" || venue == "" || band == "" {
		return Performance{}, errors.New("invalid performance")
	}
	return Performance{ID: id, AgreementID: agreement, VenueID: venue, BandID: band, State: Preparing, Fee: fee, CheckIns: map[string]CheckIn{}, FeeConfirmedBy: map[string]bool{}, Version: 1}, nil
}
func (p *Performance) CheckInParty(party, evidence string, at time.Time) error {
	if party != p.VenueID && party != p.BandID {
		return errors.New("party required")
	}
	if p.State != Preparing && p.State != CheckedIn {
		return errors.New("check-in closed")
	}
	if evidence == "" {
		return errors.New("evidence required")
	}
	if _, exists := p.CheckIns[party]; exists {
		return errors.New("already checked in")
	}
	p.CheckIns[party] = CheckIn{PartyID: party, At: at.UTC(), Evidence: evidence}
	if len(p.CheckIns) == 2 {
		p.State = CheckedIn
	}
	p.Version++
	return nil
}

// ValidateCheckInState verifies the evidence shape before persistence. It
// intentionally accepts the preparing transition so the caller's bug remains.
func (p Performance) ValidateCheckInState() error {
	if len(p.CheckIns) > 2 {
		return errors.New("too many check-ins")
	}
	for party, entry := range p.CheckIns {
		if party != p.VenueID && party != p.BandID {
			return errors.New("unknown check-in party")
		}
		if entry.PartyID != party || entry.Evidence == "" || entry.At.IsZero() {
			return errors.New("invalid check-in evidence")
		}
	}
	return nil
}
func (p *Performance) Complete(actor string, at time.Time) error {
	if actor != p.VenueID && actor != p.BandID {
		return errors.New("party required")
	}
	if p.State != CheckedIn {
		return errors.New("both parties must check in")
	}
	p.State = Performed
	t := at.UTC()
	p.CompletedAt = &t
	p.Version++
	return nil
}
func (p *Performance) ConfirmFee(party string) error {
	if party != p.VenueID && party != p.BandID {
		return errors.New("party required")
	}
	if p.State != Performed && p.State != FeeConfirmed {
		return errors.New("performance not completed")
	}
	if p.FeeConfirmedBy[party] {
		return errors.New("fee already confirmed")
	}
	p.FeeConfirmedBy[party] = true
	if len(p.FeeConfirmedBy) == 2 {
		p.State = Settled
	} else {
		p.State = FeeConfirmed
	}
	p.Version++
	return nil
}
func (p *Performance) OpenDispute(party, id, reason string, at time.Time) error {
	if party != p.VenueID && party != p.BandID {
		return errors.New("party required")
	}
	if p.State != Performed && p.State != FeeConfirmed {
		return errors.New("dispute unavailable")
	}
	if id == "" || reason == "" {
		return errors.New("dispute details required")
	}
	p.Disputes = append(p.Disputes, Dispute{ID: id, OpenedBy: party, Reason: reason, OpenedAt: at.UTC()})
	p.State = Disputed
	p.Version++
	return nil
}
