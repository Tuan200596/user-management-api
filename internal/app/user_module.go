package app

import (
	v1handler "github.com/Tuan200596/user-management-api/internal/handler/v1"
	"github.com/Tuan200596/user-management-api/internal/repository"
	"github.com/Tuan200596/user-management-api/internal/routes"
	v1routes "github.com/Tuan200596/user-management-api/internal/routes/v1"
	v1service "github.com/Tuan200596/user-management-api/internal/service/v1"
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
