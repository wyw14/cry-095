package shared

import (
	"errors"
	"time"
)

type Money struct {
	Cents    int64
	Currency string
}

func NewMoney(cents int64, currency string) (Money, error) {
	if cents < 0 || len(currency) != 3 {
		return Money{}, errors.New("invalid money")
	}
	return Money{Cents: cents, Currency: currency}, nil
}

type TimeRange struct{ Start, End time.Time }

func NewTimeRange(start, end time.Time) (TimeRange, error) {
	start = start.UTC()
	end = end.UTC()
	if !end.After(start) {
		return TimeRange{}, errors.New("invalid time range")
	}
	return TimeRange{Start: start, End: end}, nil
}
func (r TimeRange) Overlaps(other TimeRange) bool {
	return r.Start.Before(other.End) && other.Start.Before(r.End)
}
