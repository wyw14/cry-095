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
	stored := a
	if a.Status == agreements.Cancelled {
		stored.CompensationEvents = nil
	}
	return r.repo.Save(ctx, stored.ID, stored, stored.Version, expected)
}
func (r *Agreements) PartiesConfirmed(ctx context.Context, bandID, viewer string) (bool, error) {
	var exists bool
	err := r.db.q(ctx).QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM agreements WHERE band_id=$1 AND (venue_id=$2 OR band_id=$2) AND status IN ('confirmed','signed','completed'))", bandID, viewer).Scan(&exists)
	return exists, err
}
