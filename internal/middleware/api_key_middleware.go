package middleware

import (
	"crypto/subtle"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func ApiKeyMiddleware() gin.HandlerFunc {
	expectedKey := os.Getenv("API_KEY")

	return func(ctx *gin.Context) {
		if expectedKey == "" {
			ctx.AbortWithStatusJSON(
				http.StatusServiceUnavailable,
				gin.H{"error": "Service configuration unavailable"},
			)
			return
		}

		apiKey := ctx.GetHeader("X-API-Key")

		if apiKey == "" {
			ctx.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{"error": "Missing X-API-Key"},
			)
			return
		}

		if subtle.ConstantTimeCompare(
			[]byte(apiKey),
			[]byte(expectedKey),
		) != 1 {
			ctx.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{"error": "Invalid API Key"},
			)
			return
		}

		ctx.Next()
	}
}
