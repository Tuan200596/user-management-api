package routes

import (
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

func RegisterRoutes(r *gin.Engine, authService auth.TokenService, cacheService cache.RedisCacheService, routes ...Route) {

	httplogger := utils.NewLoggerWithPath("http.log", "info")

	recoverylogger := utils.NewLoggerWithPath("recovery.log", "warning")

	ratelimiterlogger := utils.NewLoggerWithPath("rate_limiter.log", "warn")

	r.Use(gzip.Gzip(gzip.DefaultCompression))
	r.Use(
		middleware.RateLimiterMiddleware(ratelimiterlogger), // Phải để đầu tiên để tránh Ddos
		middleware.CORSMiddleware(),
		middleware.TraceMiddleware(),
		middleware.LoggerMiddleware(httplogger),
		middleware.RecoveryMiddleware(recoverylogger),
		middleware.ApiKeyMiddleware(),
	)

	v1api := r.Group("/api/v1")

	middleware.InitAuthMiddleware(authService, cacheService)

	// Bảo vệ login khỏi Register
	protected := v1api.Group("")
	protected.Use(
		middleware.AuthMiddleware(),
	)

	for _, route := range routes {
		switch route.(type) {
		case *v1routes.AuthRoutes:
			route.Register(v1api)
		default:
			route.Register(protected)
		}
	}
	r.NoRoute(func(ctx *gin.Context) {
		ctx.JSON(404, gin.H{
			"error": "Not found",
			"path":  ctx.Request.URL.Path,
		})
	})
}
