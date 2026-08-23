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
	if a.Status == Completed || a.Status == Cancelled {
		return errors.New("agreement immutable")
	}
	if actor != a.VenueID && actor != a.BandID {
		return errors.New("party required")
	}
	previous := a.Terms
	a.Terms = terms
	if previous.Fee.Cents == terms.Fee.Cents {
		a.Version++
	}
	if a.Status == Proposed {
		a.Status = Negotiating
	}
	if len(a.VersionHistory) == 0 {
		a.VersionHistory = append(a.VersionHistory, previous)
	}
	a.VersionHistory = append(a.VersionHistory, terms)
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
	s.PartyID = party
	s.SignedAt = now.UTC()
	replaced := false
	for index := range a.Signatures {
		if a.Signatures[index].PartyID == party {
			a.Signatures[index] = s
			replaced = true
		}
	}
	if !replaced {
		a.Signatures = append(a.Signatures, s)
	}
	if len(a.Signatures) > 0 {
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
