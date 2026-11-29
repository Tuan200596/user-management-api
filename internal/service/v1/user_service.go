package v1service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/Tuan200596/user-management-api/internal/db/sqlc"
	"github.com/Tuan200596/user-management-api/internal/repository"
	"github.com/Tuan200596/user-management-api/internal/utils"
	"github.com/Tuan200596/user-management-api/pgk/cache"
	"github.com/Tuan200596/user-management-api/pgk/logger"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/sync/singleflight"
)

type userService struct {
	repo       repository.UserRepository
	cache      cache.RedisCacheService
	group      singleflight.Group
	countGroup singleflight.Group
}

func NewUserService(repo repository.UserRepository, redisClient *redis.Client) UserService {
	return &userService{
		repo:  repo,
		cache: cache.NewRedisCacheService(redisClient),
	}
}

func (us *userService) GetAllUsers(
	ctx *gin.Context,
	search, orderBy, sort string,
	page, limit int32,
	deleted bool,
) ([]sqlc.User, int32, error) {
	if sort == "" {
		sort = "desc"
	}
	if orderBy == "" {
		orderBy = "user_created_at"
	}
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = int32(utils.GetIntEnv("LIMIT_ITEM_ON_PER_PAGE", 10))
	}

	offset64 := (int64(page) - 1) * int64(limit)

	if offset64 > math.MaxInt32 {
		return nil, 0, utils.NewError(
			"page offset exceeds supported range",
			utils.ErrCodeBadRequest,
		)
	}

	cacheKey := us.generateCacheKey(
		search, orderBy, sort, page, limit, deleted,
	)

	type cachedResult struct {
		Users []sqlc.User `json:"users"`
		Total int32       `json:"total"`
	}

	var cached cachedResult
	if err := us.cache.Get(cacheKey, &cached); err == nil &&
		cached.Users != nil {
		return cached.Users, cached.Total, nil
	}

	resultCh := us.group.DoChan(cacheKey, func() (any, error) {
		// Kiểm tra lại cache để tránh truy vấn DB không cần thiết.
		var existing cachedResult
		if err := us.cache.Get(cacheKey, &existing); err == nil &&
			existing.Users != nil {
			return existing, nil
		}

		// Context độc lập với request đầu tiên trong singleflight.
		queryCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		offset := int32(offset64)

		users, err := us.repo.GetAllV2(
			queryCtx,
			search,
			orderBy,
			sort,
			limit,
			offset,
			deleted,
		)
		if err != nil {
			return nil, utils.WrapError(
				err,
				"failed to fetch users",
				utils.ErrCodeInternal,
			)
		}

		// Đếm tổng user thông qua cache và countGroup.
		total, err := us.getUsersCount(
			queryCtx,
			search,
			deleted,
		)
		if err != nil {
			return nil, utils.WrapError(
				err,
				"failed to count users",
				utils.ErrCodeInternal,
			)
		}

		result := cachedResult{
			Users: users,
			Total: int32(total),
		}

		if err := us.cache.Set(cacheKey, result, 10*time.Second); err != nil {
			logger.Log.Warn().
				Err(err).
				Msg("Failed to cache users list")
		}

		return result, nil
	})

	// Request hiện tại có thể dừng chờ nếu client hủy kết nối.
	select {
	case <-ctx.Request.Context().Done():
		return nil, 0, ctx.Request.Context().Err()

	case result := <-resultCh:
		if result.Err != nil {
			return nil, 0, result.Err
		}

		data := result.Val.(cachedResult)
		return data.Users, data.Total, nil
	}
}

// getUsersCount gom các truy vấn COUNT đồng thời có cùng bộ lọc.
func (us *userService) getUsersCount(
	ctx context.Context,
	search string,
	deleted bool,
) (int64, error) {
	// Dùng search nguyên bản để cache key phản ánh đúng bộ lọc SQL.
	countKey := fmt.Sprintf("users:count:%q:%t", search, deleted)

	// Kiểm tra Redis trước khi tham gia singleflight.
	var cachedTotal int64
	if err := us.cache.Get(countKey, &cachedTotal); err == nil {
		return cachedTotal, nil
	}

	resultCh := us.countGroup.DoChan(countKey, func() (any, error) {
		// Một request khác có thể đã ghi cache trong lúc chờ.
		var existingTotal int64
		if err := us.cache.Get(countKey, &existingTotal); err == nil {
			return existingTotal, nil
		}

		// Không để việc hủy một request riêng lẻ hủy truy vấn
		// COUNT đang được nhiều request cùng chờ.
		queryCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		total, err := us.repo.CountUsers(
			queryCtx,
			search,
			deleted,
		)
		if err != nil {
			return nil, err
		}

		if err := us.cache.Set(countKey, total, 10*time.Second); err != nil {
			logger.Log.Warn().
				Err(err).
				Msg("Failed to cache users count")
		}

		return total, nil
	})

	select {
	case <-ctx.Done():
		return 0, ctx.Err()

	case result := <-resultCh:
		if result.Err != nil {
			return 0, result.Err
		}

		return result.Val.(int64), nil
	}
}

func (us *userService) CreateUser(ctx *gin.Context, input sqlc.CreateUserParams) (sqlc.User, error) {
	context := ctx.Request.Context()

	input.UserEmail = utils.NormalizeString(input.UserEmail)

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.UserPassword), bcrypt.DefaultCost)
	if err != nil {
		return sqlc.User{}, utils.WrapError(err, "failed to hash password", utils.ErrCodeInternal)
	}

	input.UserPassword = string(hashedPassword)

	user, err := us.repo.Create(context, input)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return sqlc.User{}, utils.NewError("email already exist", utils.ErrCodeConflict)
		}

		return sqlc.User{}, utils.WrapError(err, "failed to create a new user", utils.ErrCodeInternal)
	}

	us.invalidateUsersCache()

	return user, nil

}

func (us *userService) GetUserByUuid(ctx *gin.Context, uuid uuid.UUID) (sqlc.User, error) {
	context := ctx.Request.Context()

	user, err := us.repo.GetByUuid(context, uuid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sqlc.User{}, utils.NewError("user not found", utils.ErrCodeNotFound)
		}

		return sqlc.User{}, utils.WrapError(err, "failed to get an user", utils.ErrCodeInternal)
	}

	return user, nil
}

func (us *userService) UpdateUser(ctx *gin.Context, input sqlc.UpdateUserParams) (sqlc.User, error) {
	context := ctx.Request.Context()

	if input.UserPassword != nil && *input.UserPassword != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(*input.UserPassword), bcrypt.DefaultCost)
		if err != nil {
			return sqlc.User{}, utils.WrapError(err, "failed to hash password", utils.ErrCodeInternal)
		}

		hashed := string(hashedPassword)
		input.UserPassword = &hashed
	}

	updatedUser, err := us.repo.Update(context, input)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sqlc.User{}, utils.NewError("user not found", utils.ErrCodeNotFound)
		}

		return sqlc.User{}, utils.WrapError(err, "failed to update user", utils.ErrCodeInternal)
	}

	us.invalidateUsersCache()

	return updatedUser, nil
}

func (us *userService) SoftDeleteUser(
	ctx *gin.Context,
	uuid uuid.UUID,
) (sqlc.User, error) {
	user, err := us.repo.SoftDelete(
		ctx.Request.Context(),
		uuid,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sqlc.User{}, utils.NewError(
				"user not found",
				utils.ErrCodeNotFound,
			)
		}

		return sqlc.User{}, utils.WrapError(
			err,
			"failed to delete user",
			utils.ErrCodeInternal,
		)
	}

	us.invalidateUsersCache()

	return user, nil
}

func (us *userService) RestoreUser(
	ctx *gin.Context,
	uuid uuid.UUID,
) (sqlc.User, error) {
	user, err := us.repo.Restore(
		ctx.Request.Context(),
		uuid,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sqlc.User{}, utils.NewError(
				"user not found",
				utils.ErrCodeNotFound,
			)
		}

		return sqlc.User{}, utils.WrapError(
			err,
			"failed to restore user",
			utils.ErrCodeInternal,
		)
	}

	us.invalidateUsersCache()

	return user, nil
}

func (us *userService) DeleteUser(ctx *gin.Context, uuid uuid.UUID) error {
	context := ctx.Request.Context()

	_, err := us.repo.Delete(context, uuid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return utils.NewError("user not found or not marked as delete for permenent removal", utils.ErrCodeNotFound)
		}

		return utils.WrapError(err, "failed to restore user", utils.ErrCodeInternal)
	}

	us.invalidateUsersCache()

	return nil
}

func (us *userService) generateCacheKey(
	search, orderBy, sort string,
	page, limit int32,
	deleted bool,
) string {
	return fmt.Sprintf(
		"users:list:%q:%q:%q:%d:%d:%t",
		search,
		orderBy,
		sort,
		page,
		limit,
		deleted,
	)
}

func (us *userService) GetAllUsersKeyset(
	ctx *gin.Context,
	cursorCreatedAt *time.Time,
	cursorUserID int32,
	limit int32,
) ([]sqlc.User, error) {
	if limit <= 0 {
		limit = 15
	}
	if limit > 100 {
		limit = 100
	}

	queryCtx, cancel := context.WithTimeout(
		ctx.Request.Context(),
		10*time.Second,
	)
	defer cancel()

	users, err := us.repo.GetAllKeyset(
		queryCtx,
		cursorCreatedAt,
		cursorUserID,
		limit,
	)
	if err != nil {
		return nil, utils.WrapError(
			err,
			"failed to fetch users with keyset pagination",
			utils.ErrCodeInternal,
		)
	}

	return users, nil
}

func (us *userService) GetAllUsersBenchOffset(
	ctx context.Context,
	page, limit int32,
) ([]sqlc.User, error) {
	if page <= 0 {
		page = 1
	}

	if limit <= 0 {
		limit = 15
	}

	// Tránh phép nhân int32 vượt giới hạn khi page quá lớn.
	offset64 := (int64(page) - 1) * int64(limit)
	if offset64 > math.MaxInt32 {
		return nil, fmt.Errorf("page offset exceeds int32 range")
	}

	queryCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	users, err := us.repo.GetAllV2(
		queryCtx,
		"",
		"user_created_at",
		"desc",
		limit,
		int32(offset64),
		false,
	)
	if err != nil {
		return nil, utils.WrapError(
			err,
			"failed to fetch benchmark OFFSET users",
			utils.ErrCodeInternal,
		)
	}

	return users, nil
}

func (us *userService) GetAllUsersKeysetV2(
	ctx *gin.Context,
	search, orderBy, sort string,
	cursorCreatedAt *time.Time,
	cursorUserID int32,
	limit int32,
) ([]sqlc.User, error) {
	if limit <= 0 {
		limit = 15
	}
	if limit > 101 {
		limit = 101
	}

	if orderBy == "" {
		orderBy = "user_created_at"
	}
	if sort == "" {
		sort = "desc"
	}

	queryCtx, cancel := context.WithTimeout(
		ctx.Request.Context(),
		10*time.Second,
	)
	defer cancel()

	return us.repo.GetAllUsersKeysetV2(
		queryCtx,
		search,
		orderBy,
		sort,
		cursorCreatedAt,
		cursorUserID,
		limit,
	)
}

func (us *userService) invalidateUsersCache() {
	if err := us.cache.Clear("users:*"); err != nil {
		logger.Log.Warn().
			Msg("Failed to invalidate users cache")
	}
}
