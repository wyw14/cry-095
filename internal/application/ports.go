package application

import (
	"context"
	"github.com/wyw14/cry-095/internal/domain/agreements"
	"github.com/wyw14/cry-095/internal/domain/applications"
	"github.com/wyw14/cry-095/internal/domain/audit"
	"github.com/wyw14/cry-095/internal/domain/bands"
	"github.com/wyw14/cry-095/internal/domain/fulfillment"
	"github.com/wyw14/cry-095/internal/domain/moderation"
	"github.com/wyw14/cry-095/internal/domain/reviews"
	"github.com/wyw14/cry-095/internal/domain/schedule"
	"github.com/wyw14/cry-095/internal/domain/shows"
	"github.com/wyw14/cry-095/internal/domain/venues"
)

type TransactionManager interface {
	WithinTransaction(context.Context, func(context.Context) error) error
}
type AgreementRepository interface {
	Get(context.Context, string) (agreements.Agreement, error)
	Save(context.Context, agreements.Agreement, int64) error
}
type ScheduleRepository interface {
	ActiveForVenue(context.Context, string) ([]schedule.Lock, error)
	ActiveForBand(context.Context, string) ([]schedule.Lock, error)
	Save(context.Context, schedule.Lock) error
	GetByAgreement(context.Context, string) (schedule.Lock, error)
}
type ApplicationRepository interface {
	Get(context.Context, string) (applications.Application, error)
	Save(context.Context, applications.Application, int64) error
	ListForRequest(context.Context, string) ([]applications.Application, error)
}
type BandRepository interface {
	Get(context.Context, string) (bands.Band, error)
	Save(context.Context, bands.Band, int64) error
}
type VenueRepository interface {
	Get(context.Context, string) (venues.Venue, error)
	Save(context.Context, venues.Venue, int64) error
}
type ShowRepository interface {
	Get(context.Context, string) (shows.Request, error)
	Save(context.Context, shows.Request, int64) error
}
type PerformanceRepository interface {
	Get(context.Context, string) (fulfillment.Performance, error)
	Save(context.Context, fulfillment.Performance, int64) error
}
type ReviewRepository interface {
	Exists(context.Context, string, string) (bool, error)
	Save(context.Context, reviews.Review) error
	Reputation(context.Context, string) (reviews.Reputation, error)
	SaveReputation(context.Context, reviews.Reputation) error
}
type ReportRepository interface {
	Save(context.Context, moderation.Report) error
	Get(context.Context, string) (moderation.Report, error)
}
type AuditRepository interface {
	Append(context.Context, audit.Event) error
}
type EventPublisher interface {
	Publish(context.Context, string, any) error
}
type IDGenerator interface{ NewID() string }
