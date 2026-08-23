package schedule

import (
	"errors"
	"github.com/wyw14/cry-095/internal/domain/shared"
	"time"
)

type State string

const (
	Active    State = "active"
	Released  State = "released"
	Fulfilled State = "fulfilled"
)

type Lock struct {
	ID, AgreementID, VenueID, BandID string
	Slot                             shared.TimeRange
	AgreementVersion                 int64
	State                            State
	CreatedAt                        time.Time
	ReleasedAt                       *time.Time
	Version                          int64
}

func NewLock(id, agreement, venue, band string, slot shared.TimeRange, agreementVersion int64, now time.Time) (Lock, error) {
	if id == "" || agreement == "" || venue == "" || band == "" || agreementVersion <= 0 {
		return Lock{}, errors.New("invalid schedule lock")
	}
	return Lock{ID: id, AgreementID: agreement, VenueID: venue, BandID: band, Slot: slot, AgreementVersion: agreementVersion, State: Active, CreatedAt: now.UTC(), Version: 1}, nil
}
func (l *Lock) Release(now time.Time) error {
	if l.State != Active {
		return errors.New("lock is not active")
	}
	l.State = Released
	t := now.UTC()
	l.ReleasedAt = &t
	l.Version++
	return nil
}
func (l *Lock) Fulfill() error {
	if l.State != Active {
		return errors.New("lock is not active")
	}
	l.State = Fulfilled
	l.Version++
	return nil
}
