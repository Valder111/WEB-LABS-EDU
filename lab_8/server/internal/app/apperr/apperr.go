package apperr

import (
	"fmt"
	"net/http"
)

// Ошибка, видимая клиенту (4xx) или структурированный конфликт; не логируется как 500 сама по себе.
type Error struct {
	Status  int
	Code    string
	Message string
	Field   string
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

func BadRequest(code, message, field string) *Error {
	return &Error{Status: http.StatusBadRequest, Code: code, Message: message, Field: field}
}

func Unauthorized(message string) *Error {
	return &Error{Status: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: message, Field: ""}
}

func Forbidden(message string) *Error {
	return &Error{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: message, Field: ""}
}

func NotFound(code, message, field string) *Error {
	return &Error{Status: http.StatusNotFound, Code: code, Message: message, Field: field}
}

func Conflict(code, message string) *Error {
	return &Error{Status: http.StatusConflict, Code: code, Message: message, Field: ""}
}

func Internal(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("internal: %w", err)
}
