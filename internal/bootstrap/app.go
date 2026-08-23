package bootstrap

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-095/internal/application"
	"github.com/wyw14/cry-095/internal/config"
	"github.com/wyw14/cry-095/internal/platform/auth"
	"github.com/wyw14/cry-095/internal/platform/clock"
	"github.com/wyw14/cry-095/internal/platform/ids"
	"github.com/wyw14/cry-095/internal/repository/postgres"
	transport "github.com/wyw14/cry-095/internal/transport/http"
	"go.uber.org/zap"
	"net/http"
	"sync/atomic"
	"time"
)

type App struct {
	Config config.Config
	Log    *zap.Logger
	DB     *postgres.DB
	Router *gin.Engine
	ready  atomic.Bool
}
type readiness struct{ value *atomic.Bool }

func (r readiness) Ready() bool { return r.value.Load() }
func New(ctx context.Context, cfg config.Config) (*App, error) {
	log, err := zap.NewProduction()
	if err != nil {
		return nil, err
	}
	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		_ = log.Sync()
		return nil, err
	}
	a := &App{Config: cfg, Log: log, DB: db}
	agreements := postgres.NewAgreements(db)
	schedules := postgres.NewSchedules(db)
	audits := postgres.NewAudits(db)
	outbox := postgres.NewOutbox(db)
	apps := postgres.NewApplications(db)
	shows := postgres.NewShows(db)
	performances := postgres.NewPerformances(db)
	reviews := postgres.NewReviews(db)
	reports := postgres.NewReports(db)
	generator := ids.New("sl")
	clk := clock.System{}
	submit := application.NewSubmitApplication(shows, apps, generator, clk.Now)
	shortlist := application.NewShortlist(apps, clk.Now)
	confirm := application.NewConfirmBooking(db, agreements, schedules, audits, generator, clk.Now)
	cancel := application.NewCancelAgreement(db, agreements, schedules, audits, outbox, generator, clk.Now)
	review := application.NewSubmitReview(db, performances, reviews, generator, clk.Now)
	report := application.NewReportAbuse(reports, audits, generator, clk.Now)
	handlers := transport.NewHandlers(submit, shortlist, confirm, cancel, review, report)
	digest := sha256.Sum256([]byte(cfg.DatabaseURL + cfg.HTTPAddr))
	signer := auth.NewSigner(hex.EncodeToString(digest[:]), clk.Now)
	a.Router = transport.NewRouter(log, signer, handlers, readiness{value: &a.ready})
	a.ready.Store(true)
	return a, nil
}
func (a *App) Serve(ctx context.Context) error {
	server := &http.Server{Addr: a.Config.HTTPAddr, Handler: a.Router, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	errors := make(chan error, 1)
	go func() { errors <- server.ListenAndServe() }()
	select {
	case err := <-errors:
		return err
	case <-ctx.Done():
		a.ready.Store(false)
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}
func (a *App) Close() { a.ready.Store(false); a.DB.Close(); _ = a.Log.Sync() }
