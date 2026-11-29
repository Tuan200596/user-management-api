package routes

import (
	"net/http"

	"github.com/Tuan200596/user-management-api/internal/middleware"
	v1routes "github.com/Tuan200596/user-management-api/internal/routes/v1"
	"github.com/Tuan200596/user-management-api/internal/utils"
	"github.com/Tuan200596/user-management-api/pgk/auth"
	"github.com/Tuan200596/user-management-api/pgk/cache"
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

type Route interface {
	Register(r *gin.RouterGroup)
}

func RegisterRoutes(
	r *gin.Engine,
	authService auth.TokenService,
	cacheService cache.RedisCacheService,
	routes ...Route,
) {
	httpLogger := utils.NewLoggerWithPath(
		"http.log",
		"info",
	)

	recoveryLogger := utils.NewLoggerWithPath(
		"recovery.log",
		"warn",
	)

	rateLimiterLogger := utils.NewLoggerWithPath(
		"rate_limiter.log",
		"warn",
	)

	r.Use(
		middleware.TraceMiddleware(),
		middleware.LoggerMiddleware(httpLogger),
		middleware.RecoveryMiddleware(recoveryLogger),
		middleware.CORSMiddleware(),
		middleware.RateLimiterMiddleware(rateLimiterLogger),
		middleware.ApiKeyMiddleware(),
		gzip.Gzip(gzip.DefaultCompression),
	)

	v1API := r.Group("/api/v1")

	middleware.InitAuthMiddleware(
		authService,
		cacheService,
	)

	protected := v1API.Group("")
	protected.Use(middleware.AuthMiddleware())

	for _, route := range routes {
		switch route.(type) {
		case *v1routes.AuthRoutes:
			route.Register(v1API)

		default:
			route.Register(protected)
		}
	}

	r.NoRoute(func(ctx *gin.Context) {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Not found",
		})
	})
}
