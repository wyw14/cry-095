package http

import (
	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-095/internal/middleware"
	"go.uber.org/zap"
	"net/http"
	"sync/atomic"
)

type Readiness interface{ Ready() bool }

func NewRouter(log *zap.Logger, verifier middleware.TokenVerifier, h *Handlers, ready Readiness) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	var requests atomic.Uint64
	r.Use(middleware.RequestID(), middleware.SecurityHeaders(), middleware.CORS(map[string]bool{"http://localhost:5173": true}), middleware.RateLimit(20, 40), middleware.Recovery(log), func(c *gin.Context) { requests.Add(1); c.Next() })
	r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/readyz", func(c *gin.Context) {
		if !ready.Ready() {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})
	r.GET("/metrics", func(c *gin.Context) {
		c.Header("Content-Type", "text/plain; version=0.0.4")
		c.String(http.StatusOK, "showlink_http_requests_total %d\n", requests.Load())
	})
	api := r.Group("/api/v1", middleware.Authenticate(verifier))
	api.POST("/applications", h.submitApplication)
	api.PATCH("/applications/:id/shortlist", middleware.RequireRole("venue_owner", "venue_admin"), h.markShortlist)
	api.POST("/agreements/:id/confirm", h.confirmBooking)
	api.POST("/agreements/:id/cancel", h.cancelAgreement)
	api.POST("/performances/:id/reviews", h.submitReview)
	api.POST("/reports", h.submitReport)
	return r
}
