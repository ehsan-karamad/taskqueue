package apperror

import (
	"encoding/json"
	"net/http"
)

// ErrorCode represents the custom error codes.
type ErrorCode string

const (
	// ErrCodeBadRequest is for invalid request bodies.
	ErrCodeBadRequest ErrorCode = "bad_request"
	// ErrCodeQueueNotFound is for when a queue is not found.
	ErrCodeQueueNotFound ErrorCode = "queue_not_found"
	// ErrCodeProjectNotFound is for when a project is not found.
	ErrCodeProjectNotFound ErrorCode = "project_not_found"
	// ErrCodeInternal is for internal server errors.
	ErrCodeInternal ErrorCode = "internal_error"
	// ErrCodeQueueExists is for when a queue already exists.
	ErrCodeQueueExists ErrorCode = "queue_exists"
	// ErrCodeProjectExists is for when a project already exists.
	ErrCodeProjectExists ErrorCode = "project_exists"
)

// AppError is the custom error type.
type AppError struct {
	Code       ErrorCode `json:"code"`
	HTTPStatus int       `json:"-"`
	Message    string    `json:"message"`
}

func (e *AppError) Error() string {
	return e.Message
}

var errorMap = map[ErrorCode]*AppError{
	ErrCodeBadRequest:      {Code: ErrCodeBadRequest, HTTPStatus: http.StatusBadRequest, Message: "Invalid request body"},
	ErrCodeQueueNotFound:   {Code: ErrCodeQueueNotFound, HTTPStatus: http.StatusNotFound, Message: "Queue not found"},
	ErrCodeProjectNotFound: {Code: ErrCodeProjectNotFound, HTTPStatus: http.StatusNotFound, Message: "Project not found"},
	ErrCodeInternal:        {Code: ErrCodeInternal, HTTPStatus: http.StatusInternalServerError, Message: "Internal server error"},
	ErrCodeQueueExists:     {Code: ErrCodeQueueExists, HTTPStatus: http.StatusConflict, Message: "Queue already exists"},
	ErrCodeProjectExists:   {Code: ErrCodeProjectExists, HTTPStatus: http.StatusConflict, Message: "Project already exists"},
}

// NewAppError creates a new AppError instance.
func NewAppError(code ErrorCode, err error) *AppError {
	appErr, ok := errorMap[code]
	if !ok {
		appErr = errorMap[ErrCodeInternal]
	}
	if err != nil {
		appErr.Message = err.Error()
	}
	return appErr
}

// RespondWithError responds with a JSON error message.
func RespondWithError(w http.ResponseWriter, err error) {
	appErr, ok := err.(*AppError)
	if !ok {
		appErr = NewAppError(ErrCodeInternal, err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(appErr.HTTPStatus)
	json.NewEncoder(w).Encode(appErr)
}
