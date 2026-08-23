package reviews

import (
	"errors"
	"time"
)

type Review struct {
	ID, PerformanceID, AuthorID, SubjectID string
	Rating                                 int
	Comment                                string
	CreatedAt                              time.Time
}

func New(id, performance, author, subject string, rating int, comment string, now time.Time) (Review, error) {
	if id == "" || performance == "" || author == "" || subject == "" || author == subject || rating < 1 || rating > 5 {
		return Review{}, errors.New("invalid review")
	}
	return Review{ID: id, PerformanceID: performance, AuthorID: author, SubjectID: subject, Rating: rating, Comment: comment, CreatedAt: now.UTC()}, nil
}

type Reputation struct {
	SubjectID                                   string
	Completed, Cancelled, Breaches, ReviewCount int
	RatingTotal                                 int
	Score                                       int
}

func (r *Reputation) ApplyReview(review Review) {
	r.ReviewCount++
	r.RatingTotal += review.Rating
	r.recalculate()
}
func (r *Reputation) ApplyFulfillment(completed bool, breach bool) {
	if completed {
		r.Completed++
	} else {
		r.Cancelled++
	}
	if breach {
		r.Breaches++
	}
	r.recalculate()
}
func (r *Reputation) recalculate() {
	base := 50 + r.Completed*3 - r.Cancelled*2 - r.Breaches*8
	if r.ReviewCount > 0 {
		base += (r.RatingTotal/r.ReviewCount - 3) * 5
	}
	if base < 0 {
		base = 0
	}
	if base > 100 {
		base = 100
	}
	r.Score = base
}
