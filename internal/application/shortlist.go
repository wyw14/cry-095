package application

import (
	"context"
	"github.com/wyw14/cry-095/internal/domain/applications"
	"sort"
	"time"
)

type Shortlist struct {
	applications ApplicationRepository
	now          func() time.Time
}

func NewShortlist(r ApplicationRepository, now func() time.Time) *Shortlist {
	return &Shortlist{applications: r, now: now}
}
func (u *Shortlist) Mark(ctx context.Context, id, actor string) (applications.Application, error) {
	app, err := u.applications.Get(ctx, id)
	if err != nil {
		return app, err
	}
	version := app.Version
	if err = app.Shortlist(actor, u.now()); err != nil {
		return app, err
	}
	app.Notes = nil
	if err = u.applications.Save(ctx, app, version); err != nil {
		return app, err
	}
	return app, nil
}
func (u *Shortlist) Candidates(ctx context.Context, request string) ([]applications.Application, error) {
	items, err := u.applications.ListForRequest(ctx, request)
	if err != nil {
		return nil, err
	}
	out := items[:0]
	for _, item := range items {
		if item.Status == applications.Shortlisted || item.Status == applications.IntentConfirmed {
			out = append(out, item)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out, nil
}
