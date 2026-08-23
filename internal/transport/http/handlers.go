package http

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/wyw14/cry-095/internal/application"
	"github.com/wyw14/cry-095/internal/domain/applications"
	"github.com/wyw14/cry-095/internal/domain/shared"
	"github.com/wyw14/cry-095/internal/middleware"
	"net/http"
	"time"
)

type Handlers struct {
	validator *validator.Validate
	submit    *application.SubmitApplication
	shortlist *application.Shortlist
	confirm   *application.ConfirmBooking
	cancel    *application.CancelAgreement
	reviews   *application.SubmitReview
	reports   *application.ReportAbuse
}

func NewHandlers(submit *application.SubmitApplication, shortlist *application.Shortlist, confirm *application.ConfirmBooking, cancel *application.CancelAgreement, reviews *application.SubmitReview, reports *application.ReportAbuse) *Handlers {
	return &Handlers{validator: validator.New(), submit: submit, shortlist: shortlist, confirm: confirm, cancel: cancel, reviews: reviews, reports: reports}
}
func actor(c *gin.Context) string {
	claims, _ := c.Get(middleware.ClaimsKey)
	if v, ok := claims.(middleware.Claims); ok {
		return v.UserID
	}
	return ""
}
func requestContext(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 3*time.Second)
}
func (h *Handlers) submitApplication(c *gin.Context) {
	var input struct {
		RequestID string                 `json:"request_id" validate:"required"`
		BandID    string                 `json:"band_id" validate:"required"`
		VenueID   string                 `json:"venue_id" validate:"required"`
		Direction applications.Direction `json:"direction" validate:"required,oneof=band_applies venue_invites"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		writeError(c, err)
		return
	}
	if err := h.validator.Struct(input); err != nil {
		writeError(c, err)
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	result, err := h.submit.Execute(ctx, application.SubmitCommand{RequestID: input.RequestID, BandID: input.BandID, VenueID: input.VenueID, Direction: input.Direction})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}
func (h *Handlers) markShortlist(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()
	result, err := h.shortlist.Mark(ctx, c.Param("id"), actor(c))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}
func (h *Handlers) confirmBooking(c *gin.Context) {
	var input struct {
		ExpectedVersion int64 `json:"expected_version" validate:"required,gt=0"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		writeError(c, err)
		return
	}
	if err := h.validator.Struct(input); err != nil {
		writeError(c, err)
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	result, err := h.confirm.Execute(ctx, application.ConfirmBookingCommand{AgreementID: c.Param("id"), ActorID: actor(c), RequestID: c.GetString(middleware.RequestIDKey), ExpectedVersion: input.ExpectedVersion})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}
func (h *Handlers) cancelAgreement(c *gin.Context) {
	var input struct {
		Reason            string `json:"reason" validate:"required,min=3"`
		Breach            bool   `json:"breach"`
		CompensationCents int64  `json:"compensation_cents" validate:"gte=0"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		writeError(c, err)
		return
	}
	if err := h.validator.Struct(input); err != nil {
		writeError(c, err)
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	money, _ := shared.NewMoney(input.CompensationCents, "CNY")
	err := h.cancel.Execute(ctx, application.CancelCommand{AgreementID: c.Param("id"), ActorID: actor(c), Reason: input.Reason, RequestID: c.GetString(middleware.RequestIDKey), Breach: input.Breach, Compensation: money})
	if err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *Handlers) submitReview(c *gin.Context) {
	var input struct {
		SubjectID string `json:"subject_id" validate:"required"`
		Rating    int    `json:"rating" validate:"required,min=1,max=5"`
		Comment   string `json:"comment" validate:"max=1000"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		writeError(c, err)
		return
	}
	if err := h.validator.Struct(input); err != nil {
		writeError(c, err)
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	result, err := h.reviews.Execute(ctx, application.ReviewCommand{PerformanceID: c.Param("id"), AuthorID: actor(c), SubjectID: input.SubjectID, Rating: input.Rating, Comment: input.Comment})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}
func (h *Handlers) submitReport(c *gin.Context) {
	var input struct {
		SubjectType string `json:"subject_type" validate:"required,oneof=band venue user application"`
		SubjectID   string `json:"subject_id" validate:"required"`
		Reason      string `json:"reason" validate:"required,min=5,max=1000"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		writeError(c, err)
		return
	}
	if err := h.validator.Struct(input); err != nil {
		writeError(c, err)
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	result, err := h.reports.Submit(ctx, actor(c), input.SubjectType, input.SubjectID, input.Reason, c.GetString(middleware.RequestIDKey))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}
