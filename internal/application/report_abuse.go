package application

import (
	"context"
	"github.com/wyw14/cry-095/internal/domain/audit"
	"github.com/wyw14/cry-095/internal/domain/moderation"
	"time"
)

type ReportAbuse struct {
	reports ReportRepository
	audits  AuditRepository
	ids     IDGenerator
	now     func() time.Time
}

func NewReportAbuse(r ReportRepository, a AuditRepository, ids IDGenerator, now func() time.Time) *ReportAbuse {
	return &ReportAbuse{reports: r, audits: a, ids: ids, now: now}
}
func (u *ReportAbuse) Submit(ctx context.Context, reporter, subjectType, subject, reason, requestID string) (moderation.Report, error) {
	report, err := moderation.NewReport(u.ids.NewID(), reporter, subjectType, subject, reason, u.now())
	if err != nil {
		return report, err
	}
	if err = u.reports.Save(ctx, report); err != nil {
		return report, err
	}
	event, err := audit.New(u.ids.NewID(), reporter, "report.created", subjectType, subject, reason, requestID, audit.HTTP, nil, report, u.now())
	if err != nil {
		return report, err
	}
	if err = u.audits.Append(ctx, event); err != nil {
		return report, err
	}
	return report, nil
}
