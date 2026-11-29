package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/Tuan200596/user-management-api/internal/db/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type SqlUserRepository struct {
	db sqlc.Querier
}

func NewSqlUserRepository(db sqlc.Querier) UserRepository {
	return &SqlUserRepository{
		db: db,
	}
}

func (ur *SqlUserRepository) GetAll(ctx context.Context, search, orderBy, sort string, limit, offset int32) ([]sqlc.User, error) {
	var (
		users []sqlc.User
		err   error
	)

	switch {
	case orderBy == "user_id" && sort == "asc":
		users, err = ur.db.ListUsersUserIdAsc(ctx, sqlc.ListUsersUserIdAscParams{
			Limit:  limit,
			Offset: offset,
			Search: search,
		})
	case orderBy == "user_id" && sort == "desc":
		users, err = ur.db.ListUsersUserIdDesc(ctx, sqlc.ListUsersUserIdDescParams{
			Limit:  limit,
			Offset: offset,
			Search: search,
		})
	case orderBy == "user_created_at" && sort == "asc":
		users, err = ur.db.ListUsersUserCreatedAtAsc(ctx, sqlc.ListUsersUserCreatedAtAscParams{
			Limit:  limit,
			Offset: offset,
			Search: search,
		})
	case orderBy == "user_created_at" && sort == "desc":
		users, err = ur.db.ListUsersUserCreatedAtDesc(ctx, sqlc.ListUsersUserCreatedAtDescParams{
			Limit:  limit,
			Offset: offset,
			Search: search,
		})
	}

	if err != nil {
		return []sqlc.User{}, err
	}

	return users, nil
}

func (ur *SqlUserRepository) GetAllV2(
	ctx context.Context,
	search, orderBy, sort string,
	limit, offset int32,
	deleted bool,
) ([]sqlc.User, error) {
	var (
		users []sqlc.User
		err   error
	)

	switch {
	case orderBy == "user_id" && sort == "desc":
		users, err = ur.db.ListUsersV2UserIDDesc(
			ctx,
			sqlc.ListUsersV2UserIDDescParams{
				Search:     search,
				Deleted:    deleted,
				PageLimit:  limit,
				PageOffset: offset,
			},
		)

	case orderBy == "user_id":
		users, err = ur.db.ListUsersV2UserIDAsc(
			ctx,
			sqlc.ListUsersV2UserIDAscParams{
				Search:     search,
				Deleted:    deleted,
				PageLimit:  limit,
				PageOffset: offset,
			},
		)

	case orderBy == "user_created_at" && sort == "desc":
		users, err = ur.db.ListUsersV2UserCreatedAtDesc(
			ctx,
			sqlc.ListUsersV2UserCreatedAtDescParams{
				Search:     search,
				Deleted:    deleted,
				PageLimit:  limit,
				PageOffset: offset,
			},
		)

	case orderBy == "user_created_at":
		users, err = ur.db.ListUsersV2UserCreatedAtAsc(
			ctx,
			sqlc.ListUsersV2UserCreatedAtAscParams{
				Search:     search,
				Deleted:    deleted,
				PageLimit:  limit,
				PageOffset: offset,
			},
		)

	default:
		// Giữ nguyên hành vi cũ:
		// orderBy không hợp lệ thì sắp xếp user_id ASC.
		users, err = ur.db.ListUsersV2UserIDAsc(
			ctx,
			sqlc.ListUsersV2UserIDAscParams{
				Search:     search,
				Deleted:    deleted,
				PageLimit:  limit,
				PageOffset: offset,
			},
		)
	}

	if err != nil {
		return []sqlc.User{}, err
	}

	return users, nil
}

func (ur *SqlUserRepository) CountUsers(ctx context.Context, search string, deleted bool) (int64, error) {
	total, err := ur.db.CountUsers(ctx, sqlc.CountUsersParams{
		Search:  search,
		Deleted: &deleted,
	})
	if err != nil {
		return 0, err
	}
	return total, nil
}

func (ur *SqlUserRepository) Create(ctx context.Context, input sqlc.CreateUserParams) (sqlc.User, error) {
	user, err := ur.db.CreateUser(ctx, input)
	if err != nil {
		return sqlc.User{}, err
	}

	return user, nil
}

func (ur *SqlUserRepository) FindByUUID(uuid string) {

}

func (ur *SqlUserRepository) Update(ctx context.Context, input sqlc.UpdateUserParams) (sqlc.User, error) {
	user, err := ur.db.UpdateUser(ctx, input)
	if err != nil {
		return sqlc.User{}, err
	}

	return user, nil
}

func (ur *SqlUserRepository) GetByUuid(ctx context.Context, uuid uuid.UUID) (sqlc.User, error) {
	user, err := ur.db.GetUser(ctx, uuid)
	if err != nil {
		return sqlc.User{}, err
	}

	return user, nil
}

func (ur *SqlUserRepository) SoftDelete(ctx context.Context, uuid uuid.UUID) (sqlc.User, error) {
	user, err := ur.db.SoftDeleteUser(ctx, uuid)
	if err != nil {
		return sqlc.User{}, err
	}

	return user, nil
}

func (ur *SqlUserRepository) Restore(ctx context.Context, uuid uuid.UUID) (sqlc.User, error) {
	user, err := ur.db.RestoreUser(ctx, uuid)
	if err != nil {
		return sqlc.User{}, err
	}

	return user, nil
}

func (ur *SqlUserRepository) Delete(ctx context.Context, uuid uuid.UUID) (sqlc.User, error) {
	user, err := ur.db.TrashUser(ctx, uuid)
	if err != nil {
		return sqlc.User{}, err
	}

	return user, nil
}

func (ur *SqlUserRepository) GetByEmail(ctx context.Context, email string) (sqlc.User, error) {
	user, err := ur.db.GetUserByEmail(ctx, email)
	if err != nil {
		return sqlc.User{}, err
	}

	return user, nil
}

func (ur *SqlUserRepository) UpdatePassword(ctx context.Context, input sqlc.UpdatePasswordParams) (sqlc.User, error) {
	user, err := ur.db.UpdatePassword(ctx, input)
	if err != nil {
		return sqlc.User{}, err
	}

	return user, nil
}

func (ur *SqlUserRepository) GetAllKeyset(
	ctx context.Context,
	cursorCreatedAt *time.Time,
	cursorUserID int32,
	limit int32,
) ([]sqlc.User, error) {
	if cursorCreatedAt == nil {
		return ur.db.GetAllUsersKeysetFirst(ctx, limit)
	}

	return ur.db.GetAllUsersKeysetNext(
		ctx,
		sqlc.GetAllUsersKeysetNextParams{
			CursorCreatedAt: *cursorCreatedAt,
			CursorUserID:    cursorUserID,
			PageLimit:       limit,
		},
	)
}
func (ur *SqlUserRepository) GetAllUsersKeysetV2(
	ctx context.Context,
	search string,
	orderBy string,
	sort string,
	cursorCreatedAt *time.Time,
	cursorUserID int32,
	limit int32,
) ([]sqlc.User, error) {
	if limit < 1 || limit > 101 {
		return nil, fmt.Errorf("limit must be between 1 and 100")
	}

	if cursorUserID < 0 {
		return nil, fmt.Errorf("invalid cursor_user_id")
	}

	switch orderBy {
	case "user_id":
		if sort == "asc" {
			return ur.db.ListUsersKeysetIDAsc(ctx, sqlc.ListUsersKeysetIDAscParams{
				Search:       search,
				CursorUserID: cursorUserID,
				PageLimit:    limit,
			})
		}

		if sort == "desc" {
			return ur.db.ListUsersKeysetIDDesc(ctx, sqlc.ListUsersKeysetIDDescParams{
				Search:       search,
				CursorUserID: cursorUserID,
				PageLimit:    limit,
			})
		}

	case "user_created_at":
		cursor := pgtype.Timestamptz{}

		if cursorCreatedAt != nil {
			if cursorUserID <= 0 {
				return nil, fmt.Errorf("invalid cursor_user_id")
			}
			cursor = pgtype.Timestamptz{
				Time:  *cursorCreatedAt,
				Valid: true,
			}
		}

		if sort == "asc" {
			return ur.db.ListUsersKeysetCreatedAsc(ctx, sqlc.ListUsersKeysetCreatedAscParams{
				Search:          search,
				CursorCreatedAt: cursor,
				CursorUserID:    cursorUserID,
				PageLimit:       limit,
			})
		}

		if sort == "desc" {
			return ur.db.ListUsersKeysetCreatedDesc(ctx, sqlc.ListUsersKeysetCreatedDescParams{
				Search:          search,
				CursorCreatedAt: cursor,
				CursorUserID:    cursorUserID,
				PageLimit:       limit,
			})
		}
	}

	return nil, fmt.Errorf("unsupported order_by or sort")
}
