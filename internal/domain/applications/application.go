package applications

import (
	"errors"
	"time"
)

type Direction string

const (
	BandApplies  Direction = "band_applies"
	VenueInvites Direction = "venue_invites"
)

type Status string

const (
	Submitted       Status = "submitted"
	Shortlisted     Status = "shortlisted"
	Declined        Status = "declined"
	Withdrawn       Status = "withdrawn"
	IntentConfirmed Status = "intent_confirmed"
)

type Note struct {
	AuthorID, Body string
	CreatedAt      time.Time
}
type Application struct {
	ID, RequestID, BandID, VenueID string
	Direction                      Direction
	Status                         Status
	Notes                          []Note
	SubmittedAt                    time.Time
	UpdatedAt                      time.Time
	Version                        int64
}

func New(id, request, band, venue string, direction Direction, now time.Time) (Application, error) {
	if id == "" || request == "" || band == "" || venue == "" {
		return Application{}, errors.New("invalid application")
	}
	return Application{ID: id, RequestID: request, BandID: band, VenueID: venue, Direction: direction, Status: Submitted, SubmittedAt: now.UTC(), UpdatedAt: now.UTC(), Version: 1}, nil
}
func (a *Application) AddNote(actor, body string, now time.Time) error {
	if actor != a.BandID && actor != a.VenueID {
		return errors.New("participant required")
	}
	if body == "" {
		return errors.New("note required")
	}
	a.Notes = append(a.Notes, Note{AuthorID: actor, Body: body, CreatedAt: now.UTC()})
	a.UpdatedAt = now.UTC()
	a.Version++
	return nil
}
func (a *Application) Shortlist(actor string, now time.Time) error {
	if actor != a.VenueID {
		return errors.New("venue required")
	}
	if a.Status != Submitted {
		return errors.New("invalid shortlist transition")
	}
	a.Status = Shortlisted
	a.UpdatedAt = now.UTC()
	a.Version++
	return nil
}
func (a *Application) ConfirmIntent(actor string, now time.Time) error {
	if actor != a.BandID && actor != a.VenueID {
		return errors.New("participant required")
	}
	if a.Status != Shortlisted {
		return errors.New("candidate not shortlisted")
	}
	a.Status = IntentConfirmed
	a.UpdatedAt = now.UTC()
	a.Version++
	return nil
}
func (a *Application) Withdraw(actor string, now time.Time) error {
	if actor != a.BandID {
		return errors.New("band required")
	}
	if a.Status == IntentConfirmed || a.Status == Declined {
		return errors.New("application already final")
	}
	a.Status = Withdrawn
	a.UpdatedAt = now.UTC()
	a.Version++
	return nil
}
