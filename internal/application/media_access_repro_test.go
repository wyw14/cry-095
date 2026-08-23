package application

import (
	"context"
	"errors"
	"github.com/wyw14/cry-095/internal/domain/bands"
	"io"
	"strings"
	"testing"
	"time"
)

type mediaBandRepo struct{ band bands.Band }

func (r mediaBandRepo) Get(context.Context, string) (bands.Band, error) { return r.band, nil }
func (r mediaBandRepo) Save(context.Context, bands.Band, int64) error   { return nil }

type deniedAgreement struct{}

func (deniedAgreement) PartiesConfirmed(context.Context, string, string) (bool, error) {
	return false, errors.New("agreement unavailable")
}

type trackingStorage struct{ opened int }

func (s *trackingStorage) Open(context.Context, string) (io.ReadCloser, error) {
	s.opened++
	return io.NopCloser(strings.NewReader("private")), nil
}
func TestNegotiationMediaDeniesViewerWhenAuthorizationFails(t *testing.T) {
	b, _ := bands.NewBand("band", "Night Signals", "owner", time.Now())
	b.Media = []bands.Media{{ID: "private", Key: "secret", Visibility: bands.Negotiation}}
	storage := &trackingStorage{}
	u := NewMediaAccess(mediaBandRepo{b}, deniedAgreement{}, storage)
	if _, err := u.Open(context.Background(), "band", "private", "venue"); err == nil {
		t.Fatal("private media was opened without confirmed authorization")
	}
	if storage.opened != 0 {
		t.Fatalf("storage opened %d times", storage.opened)
	}
}
