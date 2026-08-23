package application

import (
	"context"
	"errors"
	"github.com/wyw14/cry-095/internal/domain/applications"
	"github.com/wyw14/cry-095/internal/domain/shows"
	"time"
)

type SubmitApplication struct {
	shows        ShowRepository
	applications ApplicationRepository
	ids          IDGenerator
	now          func() time.Time
}

func NewSubmitApplication(s ShowRepository, a ApplicationRepository, ids IDGenerator, now func() time.Time) *SubmitApplication {
	return &SubmitApplication{shows: s, applications: a, ids: ids, now: now}
}

type SubmitCommand struct {
	RequestID, BandID, VenueID string
	Direction                  applications.Direction
}

func (u *SubmitApplication) Execute(ctx context.Context, cmd SubmitCommand) (applications.Application, error) {
	request, err := u.shows.Get(ctx, cmd.RequestID)
	if err != nil {
		return applications.Application{}, err
	}
	now := u.now()
	if request.Status != shows.Published {
		return applications.Application{}, errors.New("request is not accepting candidates")
	}
	if !now.Before(request.ApplyBy) {
		return applications.Application{}, errors.New("application deadline passed")
	}
	app, err := applications.New(u.ids.NewID(), request.ID, cmd.BandID, cmd.VenueID, cmd.Direction, now)
	if err != nil {
		return applications.Application{}, err
	}
	if err = u.applications.Save(ctx, app, 0); err != nil {
		return applications.Application{}, err
	}
	return app, nil
}
