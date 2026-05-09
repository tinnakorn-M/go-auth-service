package apperror

import (
	"errors"
	"fmt"
	"net/http"
)

type AppError struct {
	StatusCode int
	Code       string
	Message    string
	Err        error
}

func (e *AppError) Error() string {
	if e.Err == nil {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}

	return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(statusCode int, code string, message string, err error) *AppError {
	return &AppError{StatusCode: statusCode, Code: code, Message: message, Err: err}
}

func BadRequest(code string, message string, err error) *AppError {
	return New(http.StatusBadRequest, code, message, err)
}

func Unauthorized(message string) *AppError {
	return New(http.StatusUnauthorized, "unauthorized", message, nil)
}

func Forbidden(message string) *AppError {
	return New(http.StatusForbidden, "forbidden", message, nil)
}

func NotFound(resource string) *AppError {
	return New(http.StatusNotFound, "not_found", resource+" not found", nil)
}

func Conflict(message string, err error) *AppError {
	return New(http.StatusConflict, "conflict", message, err)
}

func Internal(message string, err error) *AppError {
	return New(http.StatusInternalServerError, "internal_error", message, err)
}

func As(err error) (*AppError, bool) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr, true
	}

	return nil, false
}
