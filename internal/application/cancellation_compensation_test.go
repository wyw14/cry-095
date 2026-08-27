package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/wyw14/cry-095/internal/domain/agreements"
	"github.com/wyw14/cry-095/internal/domain/audit"
	"github.com/wyw14/cry-095/internal/domain/schedule"
)

type cancellationTransaction struct{}

func (cancellationTransaction) WithinTransaction(ctx context.Context, work func(context.Context) error) error {
	return work(ctx)
}

type cancellationAgreementRepository struct{ value agreements.Agreement }

func (r *cancellationAgreementRepository) Get(context.Context, string) (agreements.Agreement, error) {
	return r.value, nil
}
func (r *cancellationAgreementRepository) Save(_ context.Context, value agreements.Agreement, _ int64) error {
	r.value = value
	return nil
}

type cancellationScheduleRepository struct{}

func (cancellationScheduleRepository) ActiveForVenue(context.Context, string) ([]schedule.Lock, error) {
	return nil, nil
}
func (cancellationScheduleRepository) ActiveForBand(context.Context, string) ([]schedule.Lock, error) {
	return nil, nil
}
func (cancellationScheduleRepository) Save(context.Context, schedule.Lock) error { return nil }
func (cancellationScheduleRepository) GetByAgreement(context.Context, string) (schedule.Lock, error) {
	return schedule.Lock{}, errors.New("schedule not found")
}

type cancellationAuditRepository struct{}

func (cancellationAuditRepository) Append(context.Context, audit.Event) error { return nil }

type cancellationEventPublisher struct{}

func (cancellationEventPublisher) Publish(context.Context, string, any) error { return nil }

type cancellationIDs struct{ next int }

func (i *cancellationIDs) NewID() string {
	i.next++
	return "event-id-" + string(rune('0'+i.next))
}

func TestCancellationPersistsCompensationEvent(t *testing.T) {
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	repository := &cancellationAgreementRepository{value: agreements.Agreement{ID: "agreement", RequestID: "request", VenueID: "venue", BandID: "band", Version: 1, Status: agreements.Signed}}
	service := NewCancelAgreement(cancellationTransaction{}, repository, cancellationScheduleRepository{}, cancellationAuditRepository{}, cancellationEventPublisher{}, &cancellationIDs{}, func() time.Time { return now })
	err := service.Execute(context.Background(), CancelCommand{AgreementID: "agreement", ActorID: "venue", Reason: "venue breach", RequestID: "request-id", Breach: true})
	if err != nil {
		t.Fatal(err)
	}
	if repository.value.Status != agreements.Cancelled {
		t.Fatalf("agreement was not cancelled: %s", repository.value.Status)
	}
	if len(repository.value.CompensationEvents) != 1 {
		t.Fatalf("compensation event was not persisted: %+v", repository.value.CompensationEvents)
	}
}
