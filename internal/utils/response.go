package utils

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorCode string

const (
	ErrCodeBadRequest      ErrorCode = "BAD_REQUEST"
	ErrCodeNotFound        ErrorCode = "NOT_FOUND"
	ErrCodeConflict        ErrorCode = "CONFLICT"
	ErrCodeInternal        ErrorCode = "INTERNAL_SERVER_ERROR"
	ErrCodeUnauthorized    ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden       ErrorCode = "FORBIDDEN"
	ErrCodeTooManyRequests ErrorCode = "TOO_MANY_REQUESTS"
)

type AppError struct {
	Message string
	Code    ErrorCode
	Err     error
}

type APIResponse struct {
	Status     string `json:"status"`
	Message    string `json:"message,omitempty"`
	Data       any    `json:"data,omitempty"`
	Pagination any    `json:"pagination,omitempty"`
}

// Error implements the standard error interface.
func (ae *AppError) Error() string {
	if ae == nil {
		return ""
	}

	if ae.Message != "" {
		return ae.Message
	}

	if ae.Err != nil {
		return ae.Err.Error()
	}

	return string(ae.Code)
}

// Unwrap exposes the underlying error to errors.Is
// and errors.As.
func (ae *AppError) Unwrap() error {
	if ae == nil {
		return nil
	}

	return ae.Err
}

func NewError(message string, code ErrorCode) error {
	return &AppError{
		Message: message,
		Code:    code,
	}
}

func WrapError(
	err error,
	message string,
	code ErrorCode,
) error {
	return &AppError{
		Message: message,
		Code:    code,
		Err:     err,
	}
}

func ResponseError(ctx *gin.Context, err error) {
	var appErr *AppError

	if errors.As(err, &appErr) && appErr != nil {
		status := httpStatusFromCode(appErr.Code)

		// Never expose internal errors to API clients.
		if status == http.StatusInternalServerError {
			respondInternalError(ctx)
			return
		}

		message := appErr.Message
		if message == "" {
			message = http.StatusText(status)
		}

		ctx.JSON(status, gin.H{
			"error": CapitalizeFirst(message),
			"code":  appErr.Code,
		})

		return
	}

	respondInternalError(ctx)
}

func respondInternalError(ctx *gin.Context) {
	ctx.JSON(
		http.StatusInternalServerError,
		gin.H{
			"error": "Internal server error",
			"code":  ErrCodeInternal,
		},
	)
}

func ResponseSuccess(
	ctx *gin.Context,
	status int,
	message string,
	data ...any,
) {
	resp := APIResponse{
		Status:  "success",
		Message: CapitalizeFirst(message),
	}

	if len(data) > 0 && data[0] != nil {
		if m, ok := data[0].(map[string]any); ok {
			if p, exists := m["pagination"]; exists {
				resp.Pagination = p
			}

			if d, exists := m["data"]; exists {
				resp.Data = d
			} else {
				resp.Data = m
			}
		} else {
			resp.Data = data[0]
		}
	}

	ctx.JSON(status, resp)
}

func ResponseSuccessCode(ctx *gin.Context, status int) {
	ctx.Status(status)
}

func ResponseStatusCode(ctx *gin.Context, status int) {
	ctx.Status(status)
}

func ResponseValidator(ctx *gin.Context, data any) {
	ctx.JSON(http.StatusBadRequest, data)
}

func httpStatusFromCode(code ErrorCode) int {
	switch code {
	case ErrCodeBadRequest:
		return http.StatusBadRequest

	case ErrCodeNotFound:
		return http.StatusNotFound

	case ErrCodeConflict:
		return http.StatusConflict

	case ErrCodeUnauthorized:
		return http.StatusUnauthorized

	case ErrCodeForbidden:
		return http.StatusForbidden

	case ErrCodeTooManyRequests:
		return http.StatusTooManyRequests

	default:
		return http.StatusInternalServerError
	}
}
