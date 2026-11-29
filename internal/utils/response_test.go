package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAppErrorMessage(t *testing.T) {
	err := NewError(
		"User not found",
		ErrCodeNotFound,
	)

	if err.Error() != "User not found" {
		t.Fatalf(
			"unexpected error message: %q",
			err.Error(),
		)
	}
}

func TestAppErrorUnwrap(t *testing.T) {
	originalErr := errors.New("database error")

	err := WrapError(
		originalErr,
		"Failed to get user",
		ErrCodeInternal,
	)

	if !errors.Is(err, originalErr) {
		t.Fatal("underlying error was not preserved")
	}
}

func TestAppErrorAs(t *testing.T) {
	originalErr := NewError(
		"User not found",
		ErrCodeNotFound,
	)

	wrappedErr := fmt.Errorf(
		"service failed: %w",
		originalErr,
	)

	var appErr *AppError

	if !errors.As(wrappedErr, &appErr) {
		t.Fatal("expected AppError")
	}

	if appErr.Code != ErrCodeNotFound {
		t.Fatalf(
			"unexpected error code: %s",
			appErr.Code,
		)
	}
}

func TestHTTPStatusFromCode(t *testing.T) {
	tests := []struct {
		code   ErrorCode
		status int
	}{
		{ErrCodeBadRequest, http.StatusBadRequest},
		{ErrCodeUnauthorized, http.StatusUnauthorized},
		{ErrCodeForbidden, http.StatusForbidden},
		{ErrCodeNotFound, http.StatusNotFound},
		{ErrCodeConflict, http.StatusConflict},
		{ErrCodeTooManyRequests, http.StatusTooManyRequests},
		{ErrCodeInternal, http.StatusInternalServerError},
		{"UNKNOWN_CODE", http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(string(tt.code), func(t *testing.T) {
			status := httpStatusFromCode(tt.code)

			if status != tt.status {
				t.Fatalf(
					"expected %d, got %d",
					tt.status,
					status,
				)
			}
		})
	}
}

func TestResponseErrorNotFound(t *testing.T) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)

	err := NewError(
		"User not found",
		ErrCodeNotFound,
	)

	ResponseError(ctx, err)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf(
			"expected HTTP 404, got %d",
			recorder.Code,
		)
	}

	var response map[string]any

	if err := json.Unmarshal(
		recorder.Body.Bytes(),
		&response,
	); err != nil {
		t.Fatalf("invalid response JSON: %v", err)
	}

	if response["code"] != string(ErrCodeNotFound) {
		t.Fatal("unexpected response error code")
	}
}

func TestResponseErrorWrappedAppError(t *testing.T) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)

	err := fmt.Errorf(
		"service failed: %w",
		NewError(
			"User already exists",
			ErrCodeConflict,
		),
	)

	ResponseError(ctx, err)

	if recorder.Code != http.StatusConflict {
		t.Fatalf(
			"expected HTTP 409, got %d",
			recorder.Code,
		)
	}
}

func TestResponseErrorHidesInternalDetails(t *testing.T) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)

	err := WrapError(
		errors.New("sensitive-database-details"),
		"Failed to query internal database",
		ErrCodeInternal,
	)

	ResponseError(ctx, err)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected HTTP 500, got %d",
			recorder.Code,
		)
	}

	body := recorder.Body.String()

	if strings.Contains(
		body,
		"sensitive-database-details",
	) {
		t.Fatal("internal error details were exposed")
	}

	if strings.Contains(
		body,
		"Failed to query internal database",
	) {
		t.Fatal("internal error message was exposed")
	}

	if !strings.Contains(
		body,
		"Internal server error",
	) {
		t.Fatal("expected safe error message")
	}
}

func TestResponseErrorHidesWrappedBusinessDetails(t *testing.T) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)

	err := WrapError(
		errors.New("sensitive-repository-details"),
		"User not found",
		ErrCodeNotFound,
	)

	ResponseError(ctx, err)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected HTTP 404, got %d", recorder.Code)
	}

	if strings.Contains(
		recorder.Body.String(),
		"sensitive-repository-details",
	) {
		t.Fatal("underlying error details were exposed")
	}
}

func TestResponseErrorUnknownError(t *testing.T) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)

	ResponseError(
		ctx,
		errors.New("private server details"),
	)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected HTTP 500, got %d",
			recorder.Code,
		)
	}

	if strings.Contains(
		recorder.Body.String(),
		"private server details",
	) {
		t.Fatal("unknown error details were exposed")
	}
}

func TestResponseErrorNil(t *testing.T) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)

	ResponseError(ctx, nil)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected HTTP 500, got %d",
			recorder.Code,
		)
	}
}
