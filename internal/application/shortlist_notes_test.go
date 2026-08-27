package application

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-095/internal/domain/applications"
)

type shortlistApplicationRepository struct{ value applications.Application }

func (r *shortlistApplicationRepository) Get(context.Context, string) (applications.Application, error) {
	return r.value, nil
}
func (r *shortlistApplicationRepository) Save(_ context.Context, value applications.Application, _ int64) error {
	r.value = value
	return nil
}
func (r *shortlistApplicationRepository) ListForRequest(context.Context, string) ([]applications.Application, error) {
	return []applications.Application{r.value}, nil
}

func TestShortlistingKeepsConversationNotes(t *testing.T) {
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	value, err := applications.New("application", "request", "band", "venue", applications.BandApplies, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := value.AddNote("band", "We can arrive before soundcheck", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := value.AddNote("venue", "Backline details confirmed", now.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	repository := &shortlistApplicationRepository{value: value}
	service := NewShortlist(repository, func() time.Time { return now.Add(3 * time.Minute) })
	result, err := service.Mark(context.Background(), value.ID, "venue")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Notes) != 2 || len(repository.value.Notes) != 2 {
		t.Fatalf("shortlisting removed conversation notes: result=%+v stored=%+v", result.Notes, repository.value.Notes)
	}
	if result.Notes[0].Body != "We can arrive before soundcheck" || result.Notes[1].Body != "Backline details confirmed" {
		t.Fatalf("conversation order changed: %+v", result.Notes)
	}
}
