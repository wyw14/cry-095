package postgres

import (
	"context"
	"github.com/wyw14/cry-095/internal/domain/agreements"
)

type Agreements struct {
	repo *JSONRepository[agreements.Agreement]
	db   *DB
}

func NewAgreements(db *DB) *Agreements {
	return &Agreements{repo: NewJSONRepository[agreements.Agreement](db, "agreements"), db: db}
}
func (r *Agreements) Get(ctx context.Context, id string) (agreements.Agreement, error) {
	return r.repo.Get(ctx, id)
}
func (r *Agreements) Save(ctx context.Context, a agreements.Agreement, expected int64) error {
	return r.repo.Save(ctx, a.ID, a, a.Version, expected)
}

// PartiesConfirmed reports whether the viewer is the venue party of an
// agreement with the given band that is currently in an authorizing state.
// Cancelled agreements (and proposed/negotiating ones) are excluded, so media
// access is revoked as soon as a collaboration is cancelled. The viewer is the
// venue owner's user id; agreement venue_id holds that same party id.
func (r *Agreements) PartiesConfirmed(ctx context.Context, bandID, viewer string) (bool, error) {
	var exists bool
	err := r.db.q(ctx).QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM agreements WHERE band_id=$1 AND venue_id=$2 AND status IN ('confirmed','signed','completed'))", bandID, viewer).Scan(&exists)
	return exists, err
}
