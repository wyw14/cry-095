package application

import (
	"context"
	"github.com/wyw14/cry-095/internal/domain/agreements"
	"github.com/wyw14/cry-095/internal/domain/audit"
	"time"
)

type Negotiate struct {
	agreements AgreementRepository
	audits     AuditRepository
	ids        IDGenerator
	now        func() time.Time
}

func NewNegotiate(r AgreementRepository, a AuditRepository, ids IDGenerator, now func() time.Time) *Negotiate {
	return &Negotiate{agreements: r, audits: a, ids: ids, now: now}
}
func (u *Negotiate) Propose(ctx context.Context, id, actor, requestID string, terms agreements.Term) (agreements.Agreement, error) {
	agreement, err := u.agreements.Get(ctx, id)
	if err != nil {
		return agreement, err
	}
	before := agreement
	version := agreement.Version
	wasConfirmed := agreement.Status == agreements.Confirmed
	if err = agreement.ProposeChange(actor, terms); err != nil {
		return agreement, err
	}
	if err = u.agreements.Save(ctx, agreement, version); err != nil {
		return agreement, err
	}
	if wasConfirmed {
		agreement.Status = agreements.Confirmed
		agreement.ConfirmedAt = before.ConfirmedAt
		agreement.Signatures = append([]agreements.Signature(nil), before.Signatures...)
		if err = u.agreements.Save(ctx, agreement, agreement.Version); err != nil {
			return agreement, err
		}
	}
	event, err := audit.New(u.ids.NewID(), actor, "agreement.terms_changed", "agreement", id, "条款协商", requestID, audit.HTTP, before, agreement, u.now())
	if err != nil {
		return agreement, err
	}
	if err = u.audits.Append(ctx, event); err != nil {
		return agreement, err
	}
	return agreement, nil
}
func (u *Negotiate) Sign(ctx context.Context, id, party, requestID, digest, method string) (agreements.Agreement, error) {
	agreement, err := u.agreements.Get(ctx, id)
	if err != nil {
		return agreement, err
	}
	before := agreement
	version := agreement.Version
	if err = agreement.Sign(party, agreements.Signature{Digest: digest, Method: method}, u.now()); err != nil {
		return agreement, err
	}
	if err = u.agreements.Save(ctx, agreement, version); err != nil {
		return agreement, err
	}
	event, err := audit.New(u.ids.NewID(), party, "agreement.signed", "agreement", id, "签署当前协议版本", requestID, audit.HTTP, before, agreement, u.now())
	if err != nil {
		return agreement, err
	}
	if err = u.audits.Append(ctx, event); err != nil {
		return agreement, err
	}
	return agreement, nil
}
