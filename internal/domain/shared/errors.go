package shared

import "fmt"

type Code string

const (
	CodeInvalid   Code = "INVALID_STATE"
	CodeForbidden Code = "FORBIDDEN"
	CodeConflict  Code = "RESOURCE_CONFLICT"
	CodeNotFound  Code = "NOT_FOUND"
	CodeVersion   Code = "VERSION_CONFLICT"
)

type Error struct {
	Code    Code
	Message string
	Fields  map[string]string
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }
func NewError(code Code, message string) *Error {
	return &Error{Code: code, Message: message, Fields: map[string]string{}}
}
