package agreements

import (
	"errors"
	"github.com/wyw14/cry-095/internal/domain/shared"
	"time"
)

type Status string

const (
	Proposed    Status = "proposed"
	Negotiating Status = "negotiating"
	Confirmed   Status = "confirmed"
	Signed      Status = "signed"
	Cancelled   Status = "cancelled"
	Completed   Status = "completed"
)

type Term struct {
	Fee                shared.Money
	Slot               shared.TimeRange
	Duration           time.Duration
	Equipment          []string
	CancellationNotice time.Duration
}
type Signature struct {
	PartyID, Digest, Method string
	SignedAt                time.Time
}
type Agreement struct {
	ID, RequestID, VenueID, BandID string
	Version                        int64
	Status                         Status
	Terms                          Term
	Signatures                     []Signature
	ConfirmedAt                    *time.Time
	CompensationEvents             []CompensationEvent
	VersionHistory                 []Term
}
type CompensationEvent struct {
	ID, AgreementID, Reason string
	Amount                  shared.Money
	CreatedAt               time.Time
	ActorID                 string
}

func NewAgreement(id, request, venue, band string, terms Term) (Agreement, error) {
	if id == "" || request == "" || venue == "" || band == "" {
		return Agreement{}, errors.New("invalid agreement")
	}
	return Agreement{ID: id, RequestID: request, VenueID: venue, BandID: band, Version: 1, Status: Proposed, Terms: terms, VersionHistory: []Term{terms}}, nil
}
func (a *Agreement) ProposeChange(actor string, terms Term) error {
	if a.Status == Signed || a.Status == Completed || a.Status == Cancelled {
		return errors.New("agreement immutable")
	}
	if actor != a.VenueID && actor != a.BandID {
		return errors.New("party required")
	}
	a.Terms = terms
	a.Version++
	a.Status = Negotiating
	a.VersionHistory = append(a.VersionHistory, terms)
	a.Signatures = nil
	return nil
}
func (a *Agreement) Sign(party string, s Signature, now time.Time) error {
	if a.Status == Cancelled || a.Status == Completed {
		return errors.New("agreement not signable")
	}
	if party != a.VenueID && party != a.BandID {
		return errors.New("party required")
	}
	if s.Digest == "" {
		return errors.New("signature evidence required")
	}
	for _, old := range a.Signatures {
		if old.PartyID == party {
			return errors.New("party already signed")
		}
	}
	s.PartyID = party
	s.SignedAt = now.UTC()
	a.Signatures = append(a.Signatures, s)
	if len(a.Signatures) == 2 {
		a.Status = Confirmed
		t := now.UTC()
		a.ConfirmedAt = &t
	}
	return nil
}
func (a *Agreement) AddCompensation(actor string, e CompensationEvent) error {
	if actor != a.VenueID && actor != a.BandID {
		return errors.New("party required")
	}
	if e.ID == "" || e.Reason == "" {
		return errors.New("compensation reason required")
	}
	e.AgreementID = a.ID
	e.ActorID = actor
	a.CompensationEvents = append(a.CompensationEvents, e)
	return nil
}
