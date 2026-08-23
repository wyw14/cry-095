package application

import (
	"context"
	"errors"
	"github.com/wyw14/cry-095/internal/domain/agreements"
	"github.com/wyw14/cry-095/internal/domain/audit"
	"github.com/wyw14/cry-095/internal/domain/shared"
	"time"
)

type CancelAgreement struct {
	tx         TransactionManager
	agreements AgreementRepository
	schedules  ScheduleRepository
	audits     AuditRepository
	events     EventPublisher
	ids        IDGenerator
	now        func() time.Time
}

func NewCancelAgreement(tx TransactionManager, a AgreementRepository, s ScheduleRepository, au AuditRepository, e EventPublisher, ids IDGenerator, now func() time.Time) *CancelAgreement {
	return &CancelAgreement{tx: tx, agreements: a, schedules: s, audits: au, events: e, ids: ids, now: now}
}

type CancelCommand struct {
	AgreementID, ActorID, Reason, RequestID string
	Breach                                  bool
	Compensation                            shared.Money
}

func (u *CancelAgreement) Execute(ctx context.Context, cmd CancelCommand) error {
	return u.tx.WithinTransaction(ctx, func(txctx context.Context) error {
		agreement, err := u.agreements.Get(txctx, cmd.AgreementID)
		if err != nil {
			return err
		}
		before := agreement
		if agreement.Status == agreements.Cancelled || agreement.Status == agreements.Completed {
			return errors.New("agreement already final")
		}
		if cmd.ActorID != agreement.BandID && cmd.ActorID != agreement.VenueID {
			return errors.New("party required")
		}
		if cmd.Reason == "" {
			return errors.New("cancellation reason required")
		}
		agreement.Status = agreements.Cancelled
		agreement.Version++
		if err = u.agreements.Save(txctx, agreement, before.Version); err != nil {
			return err
		}
		if cmd.Breach {
			evt := agreements.CompensationEvent{ID: u.ids.NewID(), Reason: cmd.Reason, Amount: cmd.Compensation, CreatedAt: u.now()}
			if err = agreement.AddCompensation(cmd.ActorID, evt); err != nil {
				return err
			}
		}
		lock, err := u.schedules.GetByAgreement(txctx, agreement.ID)
		if err == nil && lock.State == "active" {
			if err = lock.Release(u.now()); err != nil {
				return err
			}
			if err = u.schedules.Save(txctx, lock); err != nil {
				return err
			}
		}
		event, err := audit.New(u.ids.NewID(), cmd.ActorID, "agreement.cancelled", "agreement", agreement.ID, cmd.Reason, cmd.RequestID, audit.HTTP, before, agreement, u.now())
		if err != nil {
			return err
		}
		if err = u.audits.Append(txctx, event); err != nil {
			return err
		}
		if err = u.events.Publish(txctx, "agreement.cancelled", map[string]any{"agreement_id": agreement.ID, "breach": cmd.Breach}); err != nil {
			return err
		}
		return nil
	})
}
