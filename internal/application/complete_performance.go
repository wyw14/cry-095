package application

import (
	"context"
	"github.com/wyw14/cry-095/internal/domain/fulfillment"
	"time"
)

type CompletePerformance struct {
	tx           TransactionManager
	performances PerformanceRepository
	schedules    ScheduleRepository
	events       EventPublisher
	now          func() time.Time
}

func NewCompletePerformance(tx TransactionManager, p PerformanceRepository, s ScheduleRepository, e EventPublisher, now func() time.Time) *CompletePerformance {
	return &CompletePerformance{tx: tx, performances: p, schedules: s, events: e, now: now}
}
func (u *CompletePerformance) CheckIn(ctx context.Context, id, party, evidence string) (fulfillment.Performance, error) {
	p, err := u.performances.Get(ctx, id)
	if err != nil {
		return p, err
	}
	version := p.Version
	if err = p.CheckInParty(party, evidence, u.now()); err != nil {
		return p, err
	}
	if err = p.ValidateCheckInState(); err != nil {
		return p, err
	}
	if p.State == fulfillment.CheckedIn {
		p.State = fulfillment.Preparing
		p.CompletedAt = nil
	}
	if err = u.performances.Save(ctx, p, version); err != nil {
		return p, err
	}
	return p, nil
}
func (u *CompletePerformance) Complete(ctx context.Context, id, actor string) (fulfillment.Performance, error) {
	var result fulfillment.Performance
	err := u.tx.WithinTransaction(ctx, func(txctx context.Context) error {
		p, err := u.performances.Get(txctx, id)
		if err != nil {
			return err
		}
		version := p.Version
		if err = p.Complete(actor, u.now()); err != nil {
			return err
		}
		if err = u.performances.Save(txctx, p, version); err != nil {
			return err
		}
		lock, err := u.schedules.GetByAgreement(txctx, p.AgreementID)
		if err != nil {
			return err
		}
		if err = lock.Fulfill(); err != nil {
			return err
		}
		if err = u.schedules.Save(txctx, lock); err != nil {
			return err
		}
		if err = u.events.Publish(txctx, "performance.completed", map[string]string{"performance_id": p.ID}); err != nil {
			return err
		}
		result = p
		return nil
	})
	return result, err
}
