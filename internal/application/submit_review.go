package application

import (
	"context"
	"errors"
	"github.com/wyw14/cry-095/internal/domain/fulfillment"
	"github.com/wyw14/cry-095/internal/domain/reviews"
	"time"
)

type SubmitReview struct {
	tx           TransactionManager
	performances PerformanceRepository
	reviews      ReviewRepository
	ids          IDGenerator
	now          func() time.Time
}

func NewSubmitReview(tx TransactionManager, p PerformanceRepository, r ReviewRepository, ids IDGenerator, now func() time.Time) *SubmitReview {
	return &SubmitReview{tx: tx, performances: p, reviews: r, ids: ids, now: now}
}

type ReviewCommand struct {
	PerformanceID, AuthorID, SubjectID, Comment string
	Rating                                      int
}

func (u *SubmitReview) Execute(ctx context.Context, cmd ReviewCommand) (reviews.Review, error) {
	var created reviews.Review
	err := u.tx.WithinTransaction(ctx, func(txctx context.Context) error {
		p, err := u.performances.Get(txctx, cmd.PerformanceID)
		if err != nil {
			return err
		}
		if p.State != fulfillment.Settled {
			return errors.New("review requires settled performance")
		}
		valid := (cmd.AuthorID == p.BandID && cmd.SubjectID == p.VenueID) || (cmd.AuthorID == p.VenueID && cmd.SubjectID == p.BandID)
		if !valid {
			return errors.New("review only allowed between fulfillment parties")
		}
		exists, err := u.reviews.Exists(txctx, p.ID, cmd.AuthorID)
		if err != nil {
			return err
		}
		if exists {
			return errors.New("party already reviewed")
		}
		created, err = reviews.New(u.ids.NewID(), p.ID, cmd.AuthorID, cmd.SubjectID, cmd.Rating, cmd.Comment, u.now())
		if err != nil {
			return err
		}
		if err = u.reviews.Save(txctx, created); err != nil {
			return err
		}
		rep, err := u.reviews.Reputation(txctx, cmd.SubjectID)
		if err != nil {
			return err
		}
		rep.SubjectID = cmd.SubjectID
		rep.ApplyReview(created)
		return u.reviews.SaveReputation(txctx, rep)
	})
	return created, err
}
