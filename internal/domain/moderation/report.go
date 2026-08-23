package moderation

import (
	"errors"
	"time"
)

type Status string

const (
	Open          Status = "open"
	Investigating Status = "investigating"
	Resolved      Status = "resolved"
	Dismissed     Status = "dismissed"
)

type Report struct {
	ID, ReporterID, SubjectType, SubjectID, Reason string
	Status                                         Status
	Resolution                                     string
	CreatedAt                                      time.Time
	UpdatedAt                                      time.Time
	Version                                        int64
}

func NewReport(id, reporter, subjectType, subject, reason string, now time.Time) (Report, error) {
	if id == "" || reporter == "" || subjectType == "" || subject == "" || reason == "" {
		return Report{}, errors.New("invalid report")
	}
	return Report{ID: id, ReporterID: reporter, SubjectType: subjectType, SubjectID: subject, Reason: reason, Status: Open, CreatedAt: now.UTC(), UpdatedAt: now.UTC(), Version: 1}, nil
}
func (r *Report) Investigate(now time.Time) error {
	if r.Status != Open {
		return errors.New("report not open")
	}
	r.Status = Investigating
	r.UpdatedAt = now.UTC()
	r.Version++
	return nil
}
func (r *Report) Resolve(resolution string, dismiss bool, now time.Time) error {
	if r.Status != Investigating {
		return errors.New("report not investigated")
	}
	if resolution == "" {
		return errors.New("resolution required")
	}
	if dismiss {
		r.Status = Dismissed
	} else {
		r.Status = Resolved
	}
	r.Resolution = resolution
	r.UpdatedAt = now.UTC()
	r.Version++
	return nil
}
