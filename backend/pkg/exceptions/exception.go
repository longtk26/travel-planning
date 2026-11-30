package exceptions

import "net/http"

var (
	ErrBadRequest = func(message string, err error) *AppError {
		return NewException(http.StatusBadRequest, "BAD_REQUEST", message, err)
	}
	ErrInternalServerError = func(message string, err error) *AppError {
		return NewException(http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", message, err)
	}
	ErrNotFound = func(message string, err error) *AppError {
		return NewException(http.StatusNotFound, "NOT_FOUND", message, err)
	}
	ErrUnauthorized = func(message string, err error) *AppError {
		return NewException(http.StatusUnauthorized, "UNAUTHORIZED", message, err)
	}
	ErrForbidden = func(message string, err error) *AppError {
		return NewException(http.StatusForbidden, "FORBIDDEN", message, err)
	}
	ErrConflict = func(message string, err error) *AppError {
		return NewException(http.StatusConflict, "CONFLICT", message, err)
	}
	// ErrUnprocessable: the request is well-formed but its content cannot be used (e.g. a QR that is not a bank QR).
	ErrUnprocessable = func(message string, err error) *AppError {
		return NewException(http.StatusUnprocessableEntity, "UNPROCESSABLE_ENTITY", message, err)
	}
	ErrServiceUnavailable = func(message string, err error) *AppError {
		return NewException(http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", message, err)
	}
)

type AppError struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
	Code    string `json:"code"`
	Err     error  `json:"-"`
	// Details is extra data for the client (e.g. when a limit resets); sent as "details" when not empty.
	Details map[string]any `json:"details,omitempty"`
}

func NewException(status int, code string, message string, err error) *AppError {
	return &AppError{
		Status:  status,
		Code:    code,
		Message: message,
		Err:     err,
	}
}

func (e *AppError) Error() string {
	return e.Message
}
