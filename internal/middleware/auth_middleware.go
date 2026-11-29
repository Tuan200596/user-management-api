package middleware

import (
	"net/http"
	"strings"

	"github.com/Tuan200596/user-management-api/pgk/auth"
	"github.com/Tuan200596/user-management-api/pgk/cache"
	"github.com/gin-gonic/gin"
)

var (
	jwtService   auth.TokenService
	cacheService cache.RedisCacheService
)

func InitAuthMiddleware(
	service auth.TokenService,
	cache cache.RedisCacheService,
) {
	jwtService = service
	cacheService = cache
}

func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")

		scheme, tokenString, ok := strings.Cut(
			authHeader,
			" ",
		)

		tokenString = strings.TrimSpace(tokenString)

		if !ok ||
			!strings.EqualFold(scheme, "Bearer") ||
			tokenString == "" {

			ctx.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{
					"error": "Authorization header missing or invalid",
				},
			)

			return
		}

		payload, jti, err := jwtService.ParseAccessToken(
			tokenString,
		)

		if err != nil {
			ctx.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{
					"error": "Invalid access token",
				},
			)

			return
		}

		blacklistKey := "blacklist:" + jti

		exists, err := cacheService.Exists(blacklistKey)

		if err != nil {
			ctx.AbortWithStatusJSON(
				http.StatusServiceUnavailable,
				gin.H{
					"error": "Authentication service temporarily unavailable",
				},
			)

			return
		}

		if exists {
			ctx.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{
					"error": "Token revoked",
				},
			)

			return
		}

		ctx.Set("user_uuid", payload.UserUUID)
		ctx.Set("user_email", payload.Email)
		ctx.Set("user_role", payload.Role)

		ctx.Next()
	}
}
