package app

import (
	v1handler "duytuan.com/hocgo-lang/internal/handler/v1"
	"duytuan.com/hocgo-lang/internal/repository"
	"duytuan.com/hocgo-lang/internal/routes"
	v1routes "duytuan.com/hocgo-lang/internal/routes/v1"
	v1service "duytuan.com/hocgo-lang/internal/service/v1"
	"duytuan.com/hocgo-lang/pgk/auth"
	"duytuan.com/hocgo-lang/pgk/cache"
	"duytuan.com/hocgo-lang/pgk/mail"
	"duytuan.com/hocgo-lang/pgk/rabbitmq"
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
