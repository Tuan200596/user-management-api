package app

import (
	v1handler "duytuan.com/hocgo-lang/internal/handler/v1"
	"duytuan.com/hocgo-lang/internal/repository"
	"duytuan.com/hocgo-lang/internal/routes"
	v1routes "duytuan.com/hocgo-lang/internal/routes/v1"
	v1service "duytuan.com/hocgo-lang/internal/service/v1"
)

type UserModule struct {
	routes routes.Route
}

func NewUserModule(ctx *ModuleContext) *UserModule {

	// Intitialize repository
	userRepo := repository.NewSqlUserRepository(ctx.DB)

	// Intitialize service
	userService := v1service.NewUserService(userRepo, ctx.Redis)

	// Intitialize handler
	userHandler := v1handler.NewUserHandler(userService)

	// Intitialize routes
	userRoutes := v1routes.NewUserRoutes(userHandler)

	return &UserModule{routes: userRoutes}
}

func (m *UserModule) Routes() routes.Route {
	return m.routes
}
