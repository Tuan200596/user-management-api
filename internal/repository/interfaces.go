package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Tuan200596/user-management-api/internal/db/sqlc"
)

type UserRepository interface {
	GetAll(ctx context.Context, search, orderBy, sort string, limit, offset int32) ([]sqlc.User, error)
	GetAllV2(ctx context.Context, search, orderBy, sort string, limit, offset int32, deleted bool) ([]sqlc.User, error)
	GetAllKeyset(ctx context.Context, cursorCreatedAt *time.Time, cursorUserID int32, limit int32) ([]sqlc.User, error)
	GetAllUsersKeysetV2(ctx context.Context, search, orderBy, sort string, cursorCreatedAt *time.Time, cursorUserID int32, limit int32) ([]sqlc.User, error)
	GetByUuid(ctx context.Context, uuid uuid.UUID) (sqlc.User, error)
	CountUsers(ctx context.Context, search string, delete bool) (int64, error)
	Create(ctx context.Context, input sqlc.CreateUserParams) (sqlc.User, error)
	FindByUUID(uuid string)
	Update(ctx context.Context, input sqlc.UpdateUserParams) (sqlc.User, error)
	SoftDelete(ctx context.Context, uuid uuid.UUID) (sqlc.User, error)
	Restore(ctx context.Context, uuid uuid.UUID) (sqlc.User, error)
	Delete(ctx context.Context, uuid uuid.UUID) (sqlc.User, error)
	GetByEmail(ctx context.Context, email string) (sqlc.User, error)
	UpdatePassword(ctx context.Context, input sqlc.UpdatePasswordParams) (sqlc.User, error)
}
