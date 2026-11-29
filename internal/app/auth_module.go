package app

import (
	v1handler "github.com/Tuan200596/user-management-api/internal/handler/v1"
	"github.com/Tuan200596/user-management-api/internal/repository"
	"github.com/Tuan200596/user-management-api/internal/routes"
	v1routes "github.com/Tuan200596/user-management-api/internal/routes/v1"
	v1service "github.com/Tuan200596/user-management-api/internal/service/v1"
	"github.com/Tuan200596/user-management-api/pgk/auth"
	"github.com/Tuan200596/user-management-api/pgk/cache"
	"github.com/Tuan200596/user-management-api/pgk/mail"
	"github.com/Tuan200596/user-management-api/pgk/rabbitmq"
)

type AuthModule struct {
	routes routes.Route
}

func NewAuthModule(ctx *ModuleContext, tokenService auth.TokenService, cacheService cache.RedisCacheService, mailService mail.EmailProviderService, rabbitmqService rabbitmq.RabbitMQService) *AuthModule {
	userRepo := repository.NewSqlUserRepository(ctx.DB)
	authService := v1service.NewAuthService(userRepo, tokenService, cacheService, mailService, rabbitmqService)
	authHandler := v1handler.NewAuthHandler(authService)
	authRoutes := v1routes.NewAuthRoutes(authHandler)
	return &AuthModule{routes: authRoutes}
}

func (m *AuthModule) Routes() routes.Route {
	return m.routes
}
