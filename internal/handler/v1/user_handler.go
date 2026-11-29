package v1handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	v1dto "github.com/Tuan200596/user-management-api/internal/DTO/v1"
	v1service "github.com/Tuan200596/user-management-api/internal/service/v1"
	"github.com/Tuan200596/user-management-api/internal/utils"
	"github.com/Tuan200596/user-management-api/internal/validation"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	// Giữ chữ 's' viết thường để làm private, cấm package khác sửa đổi trực tiếp
	service v1service.UserService // Để gọi các hàm thông qua Interface UserService
}

// NewUserHandler - Cổng duy nhất để tạo Handler.
// Ép buộc phải truyền UserService vào (Dependency Injection), tránh lỗi Nil Pointer khiến sập app.
func NewUserHandler(service v1service.UserService) *UserHandler {
	return &UserHandler{
		service: service,
	}
}

func (uh *UserHandler) GetAllUser(ctx *gin.Context) {
	var params v1dto.GetUsersParams
	if err := ctx.ShouldBindQuery(&params); err != nil {
		utils.ResponseValidator(ctx, validation.HandleValidationErrors(err))
		return
	}

	if params.Page == 0 {
		params.Page = 1
	}
	if params.Limit == 0 {
		params.Limit = 10
	}

	utils.ResponseSuccess(ctx, http.StatusOK, "")
}

// Data Transfer Object (DTO) for creating a user

func (uh *UserHandler) CreateUser(ctx *gin.Context) {
	var input v1dto.CreateUserInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		utils.ResponseValidator(ctx, validation.HandleValidationErrors(err))
		return
	}

	user := input.MapCreateInputToModel()

	createdUser, err := uh.service.CreateUser(ctx, user)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	userDTO := v1dto.MapUserToDTO(createdUser)

	utils.ResponseSuccess(ctx, http.StatusCreated, "User created successfully", userDTO)
}

func (uh *UserHandler) GetUserByUUID(ctx *gin.Context) {
	var params v1dto.GetUserByUuidParam
	if err := ctx.ShouldBindUri(&params); err != nil {
		utils.ResponseValidator(ctx, validation.HandleValidationErrors(err))
		return
	}

	userUuid, err := uuid.Parse(params.Uuid)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	user, err := uh.service.GetUserByUuid(ctx, userUuid)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	userDTO := v1dto.MapUserToDTO(user)

	utils.ResponseSuccess(ctx, http.StatusOK, "Get user successfully", userDTO)
}

func (uh *UserHandler) GetUserSoftDeleted(ctx *gin.Context) {
	var params v1dto.GetUsersParams
	if err := ctx.ShouldBindQuery(&params); err != nil {
		utils.ResponseValidator(ctx, validation.HandleValidationErrors(err))
		return
	}

	users, total, err := uh.service.GetAllUsers(ctx, params.Search, params.Order, params.Sort, params.Page, params.Limit, true)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	usersDTO := v1dto.MapUsersToDTO(users)

	paginationResp := utils.NewPagiantionResponse(usersDTO, params.Page, params.Limit, total)

	utils.ResponseSuccess(ctx, http.StatusOK, "List user soft deleted successfully", paginationResp)
}

func (uh *UserHandler) GetAllUsers(ctx *gin.Context) {
	var params v1dto.GetUsersParams
	if err := ctx.ShouldBindQuery(&params); err != nil {
		utils.ResponseValidator(ctx, validation.HandleValidationErrors(err))
		return
	}

	users, total, err := uh.service.GetAllUsers(ctx, params.Search, params.Order, params.Sort, params.Page, params.Limit, false)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	usersDTO := v1dto.MapUsersToDTO(users)

	paginationResp := utils.NewPagiantionResponse(usersDTO, params.Page, params.Limit, total)

	utils.ResponseSuccess(ctx, http.StatusOK, "User list successfully", paginationResp)
}

func (uh *UserHandler) UpdateUser(ctx *gin.Context) {}

func (uh *UserHandler) SoftDeleteUser(ctx *gin.Context) {
	var params v1dto.GetUserByUuidParam
	if err := ctx.ShouldBindUri(&params); err != nil {
		utils.ResponseValidator(ctx, validation.HandleValidationErrors(err))
		return
	}

	userUuid, err := uuid.Parse(params.Uuid)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	SoftDeleteUser, err := uh.service.SoftDeleteUser(ctx, userUuid)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	userDTO := v1dto.MapUserToDTO(SoftDeleteUser)

	utils.ResponseSuccess(ctx, http.StatusOK, "User deleted successfully", userDTO)
}

func (uh *UserHandler) RestoreUser(ctx *gin.Context) {
	var params v1dto.GetUserByUuidParam
	if err := ctx.ShouldBindUri(&params); err != nil {
		utils.ResponseValidator(ctx, validation.HandleValidationErrors(err))
		return
	}

	userUuid, err := uuid.Parse(params.Uuid)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	softDeleteUser, err := uh.service.RestoreUser(ctx, userUuid)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	userDTO := v1dto.MapUserToDTO(softDeleteUser)

	utils.ResponseSuccess(ctx, http.StatusOK, "Restore user successfully", userDTO)
}
func (uh *UserHandler) DeleteUser(ctx *gin.Context) {
	var params v1dto.GetUserByUuidParam
	if err := ctx.ShouldBindUri(&params); err != nil {
		utils.ResponseValidator(ctx, validation.HandleValidationErrors(err))
		return
	}

	userUuid, err := uuid.Parse(params.Uuid)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	err = uh.service.DeleteUser(ctx, userUuid)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	utils.ResponseStatusCode(ctx, http.StatusNoContent)
}

func (uh *UserHandler) GetAllUsersKeyset(ctx *gin.Context) {
	limit := int32(15)

	if value := ctx.Query("limit"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 32)
		if err != nil || parsed <= 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "limit must be a positive integer",
			})
			return
		}
		limit = int32(parsed)
	}

	if limit > 100 {
		limit = 100
	}

	var cursorCreatedAt *time.Time
	var cursorUserID int32

	createdAt := ctx.Query("cursor_created_at")
	userID := ctx.Query("cursor_user_id")

	if createdAt != "" || userID != "" {
		if createdAt == "" || userID == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "cursor_created_at and cursor_user_id must be provided together",
			})
			return
		}

		parsedTime, err := time.Parse(time.RFC3339Nano, createdAt)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid cursor_created_at; use RFC3339 format",
			})
			return
		}

		parsedID, err := strconv.ParseInt(userID, 10, 32)
		if err != nil || parsedID <= 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid cursor_user_id",
			})
			return
		}

		cursorCreatedAt = &parsedTime
		cursorUserID = int32(parsedID)
	}

	users, err := uh.service.GetAllUsersKeyset(
		ctx,
		cursorCreatedAt,
		cursorUserID,
		limit,
	)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	usersDTO := v1dto.MapUsersToDTO(users)

	var nextCursor map[string]any
	if len(users) > 0 {
		last := users[len(users)-1]
		nextCursor = map[string]any{
			"cursor_created_at": last.UserCreatedAt.Format(time.RFC3339Nano),
			"cursor_user_id":    last.UserID,
		}
	}

	utils.ResponseSuccess(ctx, http.StatusOK, "User list retrieved successfully", gin.H{
		"data":        usersDTO,
		"next_cursor": nextCursor,
	})
}

func (uh *UserHandler) GetAllUsersBenchOffset(ctx *gin.Context) {
	var params v1dto.GetUsersParams

	if err := ctx.ShouldBindQuery(&params); err != nil {
		utils.ResponseValidator(ctx, validation.HandleValidationErrors(err))
		return
	}

	if params.Page <= 0 {
		params.Page = 1
	}
	if params.Limit <= 0 {
		params.Limit = 15
	}

	// Benchmark cố định cùng cách sắp xếp với KEYSET.
	users, err := uh.service.GetAllUsersBenchOffset(
		ctx.Request.Context(),
		params.Page,
		params.Limit,
	)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	usersDTO := v1dto.MapUsersToDTO(users)

	utils.ResponseSuccess(
		ctx,
		http.StatusOK,
		"Benchmark OFFSET users fetched successfully",
		usersDTO,
	)
}

func (uh *UserHandler) GetAllUsersKeysetV2(ctx *gin.Context) {
	var params v1dto.GetUsersKeysetParams

	if err := ctx.ShouldBindQuery(&params); err != nil {
		utils.ResponseValidator(ctx, validation.HandleValidationErrors(err))
		return
	}

	limit := params.Limit
	if limit == 0 {
		limit = 15
	}

	orderBy := params.Order
	if orderBy == "" {
		orderBy = "user_created_at"
	}

	sort := params.Sort
	if sort == "" {
		sort = "desc"
	}

	var cursorCreatedAt *time.Time
	cursorUserID := params.CursorUserID
	createdAt := ctx.Query("cursor_created_at")
	userIDProvided := ctx.Query("cursor_user_id") != ""

	// Cursor phải phù hợp với kiểu sắp xếp.
	if orderBy == "user_created_at" {
		if (createdAt == "") != !userIDProvided {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "cursor_created_at and cursor_user_id must be provided together",
			})
			return
		}

		if createdAt != "" {
			parsed, err := time.Parse(time.RFC3339Nano, createdAt)
			if err != nil || cursorUserID <= 0 {
				ctx.JSON(http.StatusBadRequest, gin.H{
					"error": "invalid cursor",
				})
				return
			}
			cursorCreatedAt = &parsed
		}
	} else {
		if createdAt != "" {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "cursor_created_at is not supported for user_id ordering",
			})
			return
		}
	}

	users, err := uh.service.GetAllUsersKeysetV2(
		ctx,
		params.Search,
		orderBy,
		sort,
		cursorCreatedAt,
		cursorUserID,
		limit+1,
	)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}

	hasNext := len(users) > int(limit)
	if hasNext {
		users = users[:limit]
	}

	usersDTO := v1dto.MapUsersToDTO(users)

	var nextCursor map[string]any
	if hasNext && len(users) > 0 {
		last := users[len(users)-1]

		nextCursor = map[string]any{
			"cursor_user_id": last.UserID,
		}

		if orderBy == "user_created_at" {
			nextCursor["cursor_created_at"] =
				last.UserCreatedAt.Format(time.RFC3339Nano)
		}
	}

	utils.ResponseSuccess(
		ctx,
		http.StatusOK,
		"User list retrieved successfully",
		gin.H{
			"data":        usersDTO,
			"has_next":    hasNext,
			"next_cursor": nextCursor,
		},
	)
}
