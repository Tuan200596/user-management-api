package auth

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/Tuan200596/user-management-api/internal/db/sqlc"
	"github.com/Tuan200596/user-management-api/internal/utils"
	"github.com/Tuan200596/user-management-api/pgk/cache"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type JWTService struct {
	cache      cache.RedisCacheService
	secret     []byte
	encryptKey []byte
}

type EncryptedPayload struct {
	UserUUID string `json:"user_uuid"`
	Email    string `json:"email"`
	Role     int32  `json:"role"`
}

type RefreshToken struct {
	Token     string    `json:"token"`
	UserUUID  string    `json:"user_uuid"`
	ExpiresAt time.Time `json:"expires_at"`
	Revoked   bool      `json:"revoked"`
}

const (
	AccessTokenTTL  = 15 * time.Minute
	RefreshTokenTTL = 24 * time.Hour

	tokenIssuer = "khoa-hoc-lap-trinh-golang"
)

func NewJWTService(
	cacheService cache.RedisCacheService,
) (TokenService, error) {
	secret := []byte(os.Getenv("JWT_SECRET"))
	encryptKey := []byte(os.Getenv("JWT_ENCRYPT_KEY"))

	if len(secret) < 32 {
		return nil, fmt.Errorf(
			"JWT_SECRET must contain at least 32 bytes",
		)
	}

	if len(encryptKey) != 16 &&
		len(encryptKey) != 24 &&
		len(encryptKey) != 32 {
		return nil, fmt.Errorf(
			"JWT_ENCRYPT_KEY must contain 16, 24 or 32 bytes",
		)
	}

	return &JWTService{
		cache:      cacheService,
		secret:     secret,
		encryptKey: encryptKey,
	}, nil
}

// Access token

func (js *JWTService) GenerateAccessToken(
	user sqlc.User,
) (string, error) {
	payload := EncryptedPayload{
		UserUUID: user.UserUuid.String(),
		Email:    user.UserEmail,
		Role:     user.UserLevel,
	}

	rawData, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	encrypted, err := utils.EncryptAES(
		rawData,
		js.encryptKey,
	)
	if err != nil {
		return "", err
	}

	now := time.Now()

	claims := jwt.MapClaims{
		"data": encrypted,
		"jti":  uuid.NewString(),
		"exp":  now.Add(AccessTokenTTL).Unix(),
		"iat":  now.Unix(),
		"iss":  tokenIssuer,
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString(js.secret)
}

func (js *JWTService) ParseToken(
	tokenString string,
) (*jwt.Token, jwt.MapClaims, error) {
	token, err := jwt.Parse(
		tokenString,
		func(t *jwt.Token) (any, error) {
			return js.secret, nil
		},
		jwt.WithValidMethods([]string{
			jwt.SigningMethodHS256.Alg(),
		}),
		jwt.WithIssuer(tokenIssuer),
		jwt.WithExpirationRequired(),
	)

	if err != nil || token == nil || !token.Valid {
		return nil, nil, utils.NewError(
			"Invalid token",
			utils.ErrCodeUnauthorized,
		)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, nil, utils.NewError(
			"Invalid claims",
			utils.ErrCodeUnauthorized,
		)
	}

	return token, claims, nil
}

func (js *JWTService) ParseAccessToken(
	tokenString string,
) (*EncryptedPayload, string, error) {
	_, claims, err := js.ParseToken(tokenString)
	if err != nil {
		return nil, "", err
	}

	jti, ok := claims["jti"].(string)
	if !ok || jti == "" {
		return nil, "", utils.NewError(
			"Invalid token identifier",
			utils.ErrCodeUnauthorized,
		)
	}

	if _, err := uuid.Parse(jti); err != nil {
		return nil, "", utils.NewError(
			"Invalid token identifier",
			utils.ErrCodeUnauthorized,
		)
	}

	payload, err := js.decryptPayload(claims)
	if err != nil {
		return nil, "", err
	}

	return payload, jti, nil
}

func (js *JWTService) DecryptAccessTokenPayload(
	tokenString string,
) (*EncryptedPayload, error) {
	payload, _, err := js.ParseAccessToken(tokenString)

	return payload, err
}

func (js *JWTService) decryptPayload(
	claims jwt.MapClaims,
) (*EncryptedPayload, error) {
	encryptedData, ok := claims["data"].(string)
	if !ok || encryptedData == "" {
		return nil, utils.NewError(
			"Invalid token payload",
			utils.ErrCodeUnauthorized,
		)
	}

	decryptedBytes, err := utils.DecryptAES(
		encryptedData,
		js.encryptKey,
	)
	if err != nil {
		return nil, utils.NewError(
			"Invalid token payload",
			utils.ErrCodeUnauthorized,
		)
	}

	var payload EncryptedPayload

	if err := json.Unmarshal(
		decryptedBytes,
		&payload,
	); err != nil {
		return nil, utils.NewError(
			"Invalid token payload",
			utils.ErrCodeUnauthorized,
		)
	}

	userUUID, err := uuid.Parse(payload.UserUUID)

	if err != nil || userUUID == uuid.Nil {
		return nil, utils.NewError(
			"Invalid token user identifier",
			utils.ErrCodeUnauthorized,
		)
	}

	return &payload, nil
}

// Refresh token

func (js *JWTService) GenerateRefreshToken(
	user sqlc.User,
) (RefreshToken, error) {
	tokenBytes := make([]byte, 32)

	if _, err := rand.Read(tokenBytes); err != nil {
		return RefreshToken{}, err
	}

	token := base64.URLEncoding.EncodeToString(tokenBytes)

	return RefreshToken{
		Token:     token,
		UserUUID:  user.UserUuid.String(),
		ExpiresAt: time.Now().Add(RefreshTokenTTL),
		Revoked:   false,
	}, nil
}

func (js *JWTService) StoreRefreshToken(
	token RefreshToken,
) error {
	cacheKey := "refresh_token:" + token.Token

	return js.cache.Set(
		cacheKey,
		token,
		RefreshTokenTTL,
	)
}

func (js *JWTService) ValidateRefreshToken(
	token string,
) (RefreshToken, error) {
	if token == "" {
		return RefreshToken{}, utils.NewError(
			"Invalid refresh token",
			utils.ErrCodeUnauthorized,
		)
	}

	cacheKey := "refresh_token:" + token

	var refreshToken RefreshToken

	err := js.cache.Get(cacheKey, &refreshToken)

	if errors.Is(err, redis.Nil) {
		return RefreshToken{}, utils.NewError(
			"Invalid or expired refresh token",
			utils.ErrCodeUnauthorized,
		)
	}

	if err != nil {
		return RefreshToken{}, utils.WrapError(
			err,
			"Cannot retrieve refresh token",
			utils.ErrCodeInternal,
		)
	}

	if refreshToken.Revoked ||
		!refreshToken.ExpiresAt.After(time.Now()) {
		return RefreshToken{}, utils.NewError(
			"Refresh token expired or revoked",
			utils.ErrCodeUnauthorized,
		)
	}

	userUUID, err := uuid.Parse(refreshToken.UserUUID)

	if err != nil || userUUID == uuid.Nil {
		return RefreshToken{}, utils.NewError(
			"Invalid refresh token data",
			utils.ErrCodeInternal,
		)
	}

	if refreshToken.Token != token {
		return RefreshToken{}, utils.NewError(
			"Invalid refresh token data",
			utils.ErrCodeInternal,
		)
	}

	return refreshToken, nil
}

func (js *JWTService) RevokeRefreshToken(
	token string,
) error {
	cacheKey := "refresh_token:" + token

	var refreshToken RefreshToken

	err := js.cache.Get(cacheKey, &refreshToken)
	if err != nil {
		return utils.WrapError(
			err,
			"Cannot get refresh token",
			utils.ErrCodeInternal,
		)
	}

	ttl := time.Until(refreshToken.ExpiresAt)
	if ttl <= 0 || refreshToken.Revoked {
		return nil
	}

	refreshToken.Revoked = true

	return js.cache.Set(
		cacheKey,
		refreshToken,
		ttl,
	)
}
