package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Tuan200596/user-management-api/internal/db/sqlc"
	"github.com/Tuan200596/user-management-api/pgk/auth"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type fakeAuthCache struct {
	revoked     bool
	existsErr   error
	existsCalls int
	lastKey     string
}

func (f *fakeAuthCache) Get(key string, dest any) error {
	return errors.New("Get is not implemented")
}

func (f *fakeAuthCache) Set(
	key string,
	value any,
	ttl time.Duration,
) error {
	return errors.New("Set is not implemented")
}

func (f *fakeAuthCache) Clear(pattern string) error {
	return errors.New("Clear is not implemented")
}

func (f *fakeAuthCache) Exists(key string) (bool, error) {
	f.existsCalls++
	f.lastKey = key

	return f.revoked, f.existsErr
}

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Restore package-level dependencies after testing.
	oldJWTService := jwtService
	oldCacheService := cacheService

	t.Cleanup(func() {
		jwtService = oldJWTService
		cacheService = oldCacheService
	})

	t.Setenv("JWT_SECRET", strings.Repeat("s", 32))
	t.Setenv("JWT_ENCRYPT_KEY", strings.Repeat("k", 32))

	tests := []struct {
		name          string
		header        string
		revoked       bool
		cacheErr      error
		expected      int
		expectedCalls int
	}{
		{
			name:     "missing_authorization",
			expected: http.StatusUnauthorized,
		},
		{
			name:     "invalid_scheme",
			header:   "Basic token",
			expected: http.StatusUnauthorized,
		},
		{
			name:     "empty_bearer_token",
			header:   "Bearer ",
			expected: http.StatusUnauthorized,
		},
		{
			name:     "invalid_token",
			header:   "Bearer invalid-token",
			expected: http.StatusUnauthorized,
		},
		{
			name:          "valid_token",
			header:        "valid",
			expected:      http.StatusOK,
			expectedCalls: 1,
		},
		{
			name:          "lowercase_bearer",
			header:        "lowercase",
			expected:      http.StatusOK,
			expectedCalls: 1,
		},
		{
			name:          "revoked_token",
			header:        "valid",
			revoked:       true,
			expected:      http.StatusUnauthorized,
			expectedCalls: 1,
		},
		{
			name:          "redis_failure",
			header:        "valid",
			cacheErr:      errors.New("Redis unavailable"),
			expected:      http.StatusServiceUnavailable,
			expectedCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeCache := &fakeAuthCache{
				revoked:   tt.revoked,
				existsErr: tt.cacheErr,
			}

			service, err := auth.NewJWTService(fakeCache)
			if err != nil {
				t.Fatal(err)
			}

			InitAuthMiddleware(service, fakeCache)

			user := sqlc.User{
				UserUuid:  uuid.New(),
				UserEmail: "test@example.com",
				UserLevel: 3,
			}

			token, err := service.GenerateAccessToken(user)
			if err != nil {
				t.Fatal(err)
			}

			_, jti, err := service.ParseAccessToken(token)
			if err != nil {
				t.Fatal(err)
			}

			header := tt.header

			switch header {
			case "valid":
				header = "Bearer " + token
			case "lowercase":
				header = "bearer " + token
			}

			router := gin.New()
			router.Use(AuthMiddleware())

			handlerCalled := false

			router.GET("/protected", func(ctx *gin.Context) {
				handlerCalled = true

				if ctx.GetString("user_uuid") != user.UserUuid.String() {
					t.Error("unexpected user UUID")
				}

				if ctx.GetString("user_email") != user.UserEmail {
					t.Error("unexpected user email")
				}

				role, exists := ctx.Get("user_role")
				if !exists || role != user.UserLevel {
					t.Error("unexpected user role")
				}

				ctx.Status(http.StatusOK)
			})

			request := httptest.NewRequest(
				http.MethodGet,
				"/protected",
				nil,
			)

			if header != "" {
				request.Header.Set(
					"Authorization",
					header,
				)
			}

			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, request)

			if recorder.Code != tt.expected {
				t.Fatalf(
					"expected HTTP %d, got %d",
					tt.expected,
					recorder.Code,
				)
			}

			if handlerCalled != (tt.expected == http.StatusOK) {
				t.Fatal("unexpected handler execution")
			}

			if fakeCache.existsCalls != tt.expectedCalls {
				t.Fatalf(
					"expected %d blacklist checks, got %d",
					tt.expectedCalls,
					fakeCache.existsCalls,
				)
			}

			if tt.expectedCalls > 0 &&
				fakeCache.lastKey != "blacklist:"+jti {
				t.Fatal("unexpected blacklist key")
			}
		})
	}
}
