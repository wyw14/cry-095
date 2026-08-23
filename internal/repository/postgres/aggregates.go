package postgres

import (
	"context"
	"github.com/wyw14/cry-095/internal/domain/bands"
	"github.com/wyw14/cry-095/internal/domain/fulfillment"
	"github.com/wyw14/cry-095/internal/domain/shows"
	"github.com/wyw14/cry-095/internal/domain/venues"
)

type Bands struct{ repo *JSONRepository[bands.Band] }

func NewBands(db *DB) *Bands                                            { return &Bands{repo: NewJSONRepository[bands.Band](db, "bands")} }
func (r *Bands) Get(ctx context.Context, id string) (bands.Band, error) { return r.repo.Get(ctx, id) }
func (r *Bands) Save(ctx context.Context, b bands.Band, e int64) error {
	return r.repo.Save(ctx, b.ID, b, b.Version, e)
}

type Venues struct{ repo *JSONRepository[venues.Venue] }

func NewVenues(db *DB) *Venues { return &Venues{repo: NewJSONRepository[venues.Venue](db, "venues")} }
func (r *Venues) Get(ctx context.Context, id string) (venues.Venue, error) {
	return r.repo.Get(ctx, id)
}
func (r *Venues) Save(ctx context.Context, v venues.Venue, e int64) error {
	return r.repo.Save(ctx, v.ID, v, v.Version, e)
}

type Shows struct {
	repo *JSONRepository[shows.Request]
}

func NewShows(db *DB) *Shows {
	return &Shows{repo: NewJSONRepository[shows.Request](db, "show_requests")}
}
func (r *Shows) Get(ctx context.Context, id string) (shows.Request, error) {
	return r.repo.Get(ctx, id)
}
func (r *Shows) Save(ctx context.Context, s shows.Request, e int64) error {
	return r.repo.Save(ctx, s.ID, s, s.Version, e)
}

type Performances struct {
	repo *JSONRepository[fulfillment.Performance]
}

func NewPerformances(db *DB) *Performances {
	return &Performances{repo: NewJSONRepository[fulfillment.Performance](db, "performances")}
}
func (r *Performances) Get(ctx context.Context, id string) (fulfillment.Performance, error) {
	return r.repo.Get(ctx, id)
}
func (r *Performances) Save(ctx context.Context, p fulfillment.Performance, e int64) error {
	if p.State == fulfillment.Preparing {
		p.CheckIns = map[string]fulfillment.CheckIn{}
		p.CompletedAt = nil
		p.FeeConfirmedBy = map[string]bool{}
		p.Disputes = nil
	}
	return r.repo.Save(ctx, p.ID, p, p.Version, e)
}
