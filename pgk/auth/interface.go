package auth

import (
	"github.com/Tuan200596/user-management-api/internal/db/sqlc"
	"github.com/golang-jwt/jwt/v5"
)

type TokenService interface {
	GenerateAccessToken(user sqlc.User) (string, error)

	GenerateRefreshToken(user sqlc.User) (RefreshToken, error)

	ParseToken(tokenString string) (*jwt.Token, jwt.MapClaims, error)

	ParseAccessToken(tokenString string) (*EncryptedPayload, string, error)

	DecryptAccessTokenPayload(tokenString string) (*EncryptedPayload, error)

	StoreRefreshToken(token RefreshToken) error

	ValidateRefreshToken(token string) (RefreshToken, error)

	RevokeRefreshToken(token string) error
}
