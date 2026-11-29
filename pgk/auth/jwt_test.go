package auth

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Tuan200596/user-management-api/internal/db/sqlc"
	"github.com/Tuan200596/user-management-api/internal/utils"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func newTestJWTService() *JWTService {
	return &JWTService{
		secret:     bytes.Repeat([]byte{1}, 32),
		encryptKey: bytes.Repeat([]byte{2}, 32),
	}
}

func newTestUser() sqlc.User {
	return sqlc.User{
		UserUuid:   uuid.New(),
		UserEmail:  "test@example.com",
		UserStatus: 1,
		UserLevel:  3,
	}
}

func newTestClaims(
	t *testing.T,
	service *JWTService,
) jwt.MapClaims {
	t.Helper()

	token, err := service.GenerateAccessToken(
		newTestUser(),
	)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	_, claims, err := service.ParseToken(token)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}

	return claims
}

func signTestToken(
	t *testing.T,
	claims jwt.MapClaims,
	method jwt.SigningMethod,
	secret []byte,
) string {
	t.Helper()

	token := jwt.NewWithClaims(method, claims)

	signed, err := token.SignedString(secret)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	return signed
}

func TestNewJWTServiceValidConfig(t *testing.T) {
	t.Setenv("JWT_SECRET", strings.Repeat("s", 32))
	t.Setenv("JWT_ENCRYPT_KEY", strings.Repeat("k", 32))

	service, err := NewJWTService(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if service == nil {
		t.Fatal("expected JWT service")
	}
}

func TestNewJWTServiceInvalidSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "short")
	t.Setenv("JWT_ENCRYPT_KEY", strings.Repeat("k", 32))

	if _, err := NewJWTService(nil); err == nil {
		t.Fatal("expected invalid JWT secret error")
	}
}

func TestNewJWTServiceInvalidAESKey(t *testing.T) {
	t.Setenv("JWT_SECRET", strings.Repeat("s", 32))
	t.Setenv("JWT_ENCRYPT_KEY", "short")

	if _, err := NewJWTService(nil); err == nil {
		t.Fatal("expected invalid AES key error")
	}
}

func TestParseAccessTokenValid(t *testing.T) {
	service := newTestJWTService()
	user := newTestUser()

	token, err := service.GenerateAccessToken(user)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	payload, jti, err := service.ParseAccessToken(token)
	if err != nil {
		t.Fatalf("parse access token: %v", err)
	}

	if payload.UserUUID != user.UserUuid.String() {
		t.Fatal("unexpected user UUID")
	}

	if payload.Email != user.UserEmail {
		t.Fatal("unexpected user email")
	}

	if payload.Role != user.UserLevel {
		t.Fatal("unexpected user role")
	}

	if _, err := uuid.Parse(jti); err != nil {
		t.Fatal("invalid token identifier")
	}
}

func TestParseAccessTokenInvalidClaims(t *testing.T) {
	tests := []struct {
		name   string
		change func(jwt.MapClaims)
	}{
		{
			name: "expired",
			change: func(claims jwt.MapClaims) {
				claims["exp"] = time.Now().
					Add(-time.Minute).Unix()
			},
		},
		{
			name: "missing_expiration",
			change: func(claims jwt.MapClaims) {
				delete(claims, "exp")
			},
		},
		{
			name: "wrong_issuer",
			change: func(claims jwt.MapClaims) {
				claims["iss"] = "invalid-issuer"
			},
		},
		{
			name: "missing_jti",
			change: func(claims jwt.MapClaims) {
				delete(claims, "jti")
			},
		},
		{
			name: "invalid_jti",
			change: func(claims jwt.MapClaims) {
				claims["jti"] = "invalid-uuid"
			},
		},
		{
			name: "missing_payload",
			change: func(claims jwt.MapClaims) {
				delete(claims, "data")
			},
		},
		{
			name: "invalid_payload",
			change: func(claims jwt.MapClaims) {
				claims["data"] = "invalid-ciphertext"
			},
		},
		{
			name: "short_ciphertext",
			change: func(claims jwt.MapClaims) {
				claims["data"] = "AA=="
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := newTestJWTService()

			claims := newTestClaims(t, service)
			tt.change(claims)

			token := signTestToken(
				t,
				claims,
				jwt.SigningMethodHS256,
				service.secret,
			)

			if _, _, err := service.ParseAccessToken(token); err == nil {
				t.Fatal("expected invalid access token error")
			}
		})
	}
}

func TestParseAccessTokenWrongSignature(t *testing.T) {
	service := newTestJWTService()
	claims := newTestClaims(t, service)

	token := signTestToken(
		t,
		claims,
		jwt.SigningMethodHS256,
		bytes.Repeat([]byte{3}, 32),
	)

	if _, _, err := service.ParseAccessToken(token); err == nil {
		t.Fatal("expected invalid signature error")
	}
}

func TestParseAccessTokenWrongAlgorithm(t *testing.T) {
	service := newTestJWTService()
	claims := newTestClaims(t, service)

	token := signTestToken(
		t,
		claims,
		jwt.SigningMethodHS384,
		service.secret,
	)

	if _, _, err := service.ParseAccessToken(token); err == nil {
		t.Fatal("expected invalid signing algorithm error")
	}
}

func TestParseAccessTokenInvalidUserUUID(t *testing.T) {
	service := newTestJWTService()
	claims := newTestClaims(t, service)

	payload := EncryptedPayload{
		UserUUID: "invalid-user-uuid",
		Email:    "test@example.com",
		Role:     3,
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}

	encrypted, err := utils.EncryptAES(
		raw,
		service.encryptKey,
	)
	if err != nil {
		t.Fatal(err)
	}

	claims["data"] = encrypted

	token := signTestToken(
		t,
		claims,
		jwt.SigningMethodHS256,
		service.secret,
	)

	if _, _, err := service.ParseAccessToken(token); err == nil {
		t.Fatal("expected invalid user UUID error")
	}
}

func TestParseAccessTokenMalformed(t *testing.T) {
	service := newTestJWTService()

	if _, _, err := service.ParseAccessToken("invalid-token"); err == nil {
		t.Fatal("expected malformed token error")
	}
}
