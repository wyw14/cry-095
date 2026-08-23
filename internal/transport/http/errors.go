package http

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/wyw14/cry-095/internal/domain/shared"
	"github.com/wyw14/cry-095/internal/middleware"
	"net/http"
)

type errorResponse struct {
	Code        string            `json:"code"`
	Message     string            `json:"message"`
	FieldErrors map[string]string `json:"field_errors"`
	RequestID   string            `json:"request_id"`
}

func writeError(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	response := errorResponse{Code: "INTERNAL_ERROR", Message: "服务暂时不可用", FieldErrors: map[string]string{}, RequestID: c.GetString(middleware.RequestIDKey)}
	var domain *shared.Error
	if errors.As(err, &domain) {
		response.Code = string(domain.Code)
		response.Message = domain.Message
		response.FieldErrors = domain.Fields
		switch domain.Code {
		case shared.CodeForbidden:
			status = http.StatusForbidden
		case shared.CodeNotFound:
			status = http.StatusNotFound
		case shared.CodeConflict, shared.CodeVersion:
			status = http.StatusConflict
		default:
			status = http.StatusUnprocessableEntity
		}
	}
	var validation validator.ValidationErrors
	if errors.As(err, &validation) {
		status = http.StatusBadRequest
		response.Code = "VALIDATION_ERROR"
		response.Message = "请求参数有误"
		for _, field := range validation {
			response.FieldErrors[field.Field()] = field.Tag()
		}
	}
	c.AbortWithStatusJSON(status, response)
}
