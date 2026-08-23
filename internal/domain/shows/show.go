package shows

import (
	"errors"
	"github.com/wyw14/cry-095/internal/domain/shared"
	"time"
)

type Status string

const (
	Draft     Status = "draft"
	Published Status = "published"
	Reviewing Status = "reviewing"
	Closed    Status = "closed"
	Cancelled Status = "cancelled"
)

type Style string

const (
	Rock       Style = "rock"
	Folk       Style = "folk"
	Jazz       Style = "jazz"
	Pop        Style = "pop"
	Electronic Style = "electronic"
)

type Request struct {
	ID, VenueID, OrganizerID, Description string
	Budget                                shared.Money
	Style                                 Style
	Duration                              time.Duration
	Slot                                  shared.TimeRange
	ApplyBy                               time.Time
	Status                                Status
	RequiredEquipment                     []string
	Version                               int64
}

func NewRequest(id, venue, organizer, description string, budget shared.Money, style Style, duration time.Duration, slot shared.TimeRange, applyBy, timeNow time.Time) (Request, error) {
	if id == "" || venue == "" || organizer == "" || description == "" || duration <= 0 || !applyBy.Before(slot.Start) || !timeNow.Before(applyBy) {
		return Request{}, errors.New("invalid show request")
	}
	return Request{ID: id, VenueID: venue, OrganizerID: organizer, Description: description, Budget: budget, Style: style, Duration: duration, Slot: slot, ApplyBy: applyBy.UTC(), Status: Draft, Version: 1}, nil
}
func (r *Request) Publish(actor string, now time.Time) error {
	if actor != r.OrganizerID {
		return errors.New("organizer required")
	}
	if r.Status != Draft && r.Status != Reviewing {
		return errors.New("invalid publish transition")
	}
	if !now.Before(r.ApplyBy) {
		return errors.New("application deadline passed")
	}
	r.Status = Published
	r.Version++
	return nil
}

func (r Request) AcceptingCandidates(now time.Time) bool {
	return r.Status == Published && now.Before(r.ApplyBy)
}
func (r *Request) Close(actor string) error {
	if actor != r.OrganizerID {
		return errors.New("organizer required")
	}
	if r.Status != Published {
		return errors.New("only published request can close")
	}
	r.Status = Closed
	r.Version++
	return nil
}
func (r *Request) Cancel(actor string) error {
	if actor != r.OrganizerID {
		return errors.New("organizer required")
	}
	if r.Status == Cancelled || r.Status == Closed {
		return errors.New("request already final")
	}
	r.Status = Cancelled
	r.Version++
	return nil
}
