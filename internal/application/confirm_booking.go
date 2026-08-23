package application

import (
	"context"
	"errors"
	"github.com/wyw14/cry-095/internal/domain/agreements"
	"github.com/wyw14/cry-095/internal/domain/audit"
	"github.com/wyw14/cry-095/internal/domain/schedule"
	"time"
)

var ErrScheduleConflict = errors.New("venue or band schedule conflicts")

type ConfirmBooking struct {
	tx         TransactionManager
	agreements AgreementRepository
	schedules  ScheduleRepository
	audits     AuditRepository
	ids        IDGenerator
	now        func() time.Time
}

func NewConfirmBooking(tx TransactionManager, a AgreementRepository, s ScheduleRepository, au AuditRepository, ids IDGenerator, now func() time.Time) *ConfirmBooking {
	return &ConfirmBooking{tx: tx, agreements: a, schedules: s, audits: au, ids: ids, now: now}
}

type ConfirmBookingCommand struct {
	AgreementID, ActorID, RequestID string
	ExpectedVersion                 int64
}

func (u *ConfirmBooking) Execute(ctx context.Context, cmd ConfirmBookingCommand) (schedule.Lock, error) {
	var created schedule.Lock
	agreement, err := u.agreements.Get(ctx, cmd.AgreementID)
	if err != nil {
		return created, err
	}
	if agreement.Version != cmd.ExpectedVersion {
		return created, errors.New("agreement version changed")
	}
	if agreement.Status != agreements.Confirmed {
		return created, errors.New("both parties must confirm current terms")
	}
	venueLocks, err := u.schedules.ActiveForVenue(ctx, agreement.VenueID)
	if err != nil {
		return created, err
	}
	bandLocks, err := u.schedules.ActiveForBand(ctx, agreement.BandID)
	if err != nil {
		return created, err
	}
	for _, lock := range append(venueLocks, bandLocks...) {
		if lock.State == schedule.Active && lock.Slot.Overlaps(agreement.Terms.Slot) {
			return created, ErrScheduleConflict
		}
	}
	created, err = schedule.NewLock(u.ids.NewID(), agreement.ID, agreement.VenueID, agreement.BandID, agreement.Terms.Slot, agreement.Version, u.now())
	if err != nil {
		return created, err
	}
	if err = u.schedules.Save(ctx, created); err != nil {
		return created, err
	}
	event, err := audit.New(u.ids.NewID(), cmd.ActorID, "schedule.locked", "agreement", agreement.ID, "双方确认当前协议版本", cmd.RequestID, audit.HTTP, nil, created, u.now())
	if err != nil {
		return created, err
	}
	if err = u.audits.Append(ctx, event); err != nil {
		return created, err
	}
	return created, nil
}
