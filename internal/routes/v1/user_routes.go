package v1routes

import (
	v1handler "github.com/Tuan200596/user-management-api/internal/handler/v1"
	"github.com/Tuan200596/user-management-api/internal/utils"
	"github.com/gin-gonic/gin"
)

type UserRoutes struct {
	handler *v1handler.UserHandler
}

func NewUserRoutes(handler *v1handler.UserHandler) *UserRoutes {
	return &UserRoutes{
		handler: handler,
	}
}

func (ur *UserRoutes) Register(r *gin.RouterGroup) {
	users := r.Group("/users")
	{
		users.GET("", ur.handler.GetAllUsersKeysetV2)
		users.POST("", ur.handler.CreateUser)
		users.GET("/:uuid", ur.handler.GetUserByUUID)
		users.GET("/soft-deleted", ur.handler.GetUserSoftDeleted)
		users.PUT("/:uuid", ur.handler.UpdateUser)
		users.DELETE("/:uuid", ur.handler.SoftDeleteUser)
		users.PUT("/:uuid/restore", ur.handler.RestoreUser)
		users.DELETE("/:uuid/trash", ur.handler.DeleteUser)
		users.GET("/keyset", ur.handler.GetAllUsersKeyset)
		users.GET("/keyset-v2", ur.handler.GetAllUsersKeysetV2)
		if utils.GetEnv("APP_ENV", "") == "perf" {
			users.GET("/bench-offset", ur.handler.GetAllUsersBenchOffset)
		}
	}
}
