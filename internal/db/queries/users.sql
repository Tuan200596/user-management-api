-- name: CountUsers :one
SELECT count(*)
FROM users
WHERE (
    sqlc.narg(deleted)::bool IS NULL
    OR (sqlc.narg(deleted)::bool = TRUE AND user_deleted_at IS NOT NULL)
    OR (sqlc.narg(deleted)::bool = FALSE AND user_deleted_at IS NULL)
) AND (
    sqlc.narg(search)::TEXT IS NULL
    OR sqlc.narg(search)::TEXT = ''
    OR user_email ILIKE '%' || sqlc.narg(search) || '%'
    OR user_fullname ILIKE '%' || sqlc.narg(search) || '%'
);

-- name: CreateUser :one
INSERT INTO users (
    user_email,
    user_password,
    user_fullname,
    user_age,
    user_status,
    user_level
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING user_id, user_uuid, user_email, user_password, user_fullname, user_age, user_status, user_level, user_deleted_at, user_created_at, user_updated_at;

-- name: GetAllUsersKeysetFirst :many
SELECT user_id, user_uuid, user_email, user_password, user_fullname, user_age, user_status, user_level, user_deleted_at, user_created_at, user_updated_at
FROM users
WHERE user_deleted_at IS NULL
ORDER BY user_created_at DESC, user_id DESC
LIMIT sqlc.arg(page_limit);

-- name: GetAllUsersKeysetNext :many
SELECT user_id, user_uuid, user_email, user_password, user_fullname, user_age, user_status, user_level, user_deleted_at, user_created_at, user_updated_at
FROM users
WHERE user_deleted_at IS NULL
  AND (user_created_at, user_id) <
      (
          sqlc.arg(cursor_created_at)::timestamptz,
          sqlc.arg(cursor_user_id)::integer
      )
ORDER BY user_created_at DESC, user_id DESC
LIMIT sqlc.arg(page_limit);

-- name: GetUser :one
SELECT user_id, user_uuid, user_email, user_password, user_fullname, user_age, user_status, user_level, user_deleted_at, user_created_at, user_updated_at FROM users
WHERE user_deleted_at IS NULL
AND user_uuid = $1;

-- name: GetUserByEmail :one
SELECT user_id, user_uuid, user_email, user_password, user_fullname, user_age, user_status, user_level, user_deleted_at, user_created_at, user_updated_at FROM users
WHERE user_deleted_at IS NULL
AND user_email = $1;

-- name: ListUsersKeysetCreatedAsc :many
SELECT user_id, user_uuid, user_email, user_password, user_fullname, user_age, user_status, user_level, user_deleted_at, user_created_at, user_updated_at
FROM users
WHERE user_deleted_at IS NULL
  AND (
    sqlc.arg(search)::text = ''
    OR user_email ILIKE '%' || sqlc.arg(search)::text || '%'
    OR user_fullname ILIKE '%' || sqlc.arg(search)::text || '%'
  )
  AND (
    sqlc.narg(cursor_created_at)::timestamptz IS NULL
    OR (user_created_at, user_id) >
       (
         sqlc.narg(cursor_created_at)::timestamptz,
         sqlc.arg(cursor_user_id)::integer
       )
  )
ORDER BY user_created_at ASC, user_id ASC
LIMIT sqlc.arg(page_limit);

-- name: ListUsersKeysetCreatedDesc :many
SELECT user_id, user_uuid, user_email, user_password, user_fullname, user_age, user_status, user_level, user_deleted_at, user_created_at, user_updated_at
FROM users
WHERE user_deleted_at IS NULL
  AND (
    sqlc.arg(search)::text = ''
    OR user_email ILIKE '%' || sqlc.arg(search)::text || '%'
    OR user_fullname ILIKE '%' || sqlc.arg(search)::text || '%'
  )
  AND (
    sqlc.narg(cursor_created_at)::timestamptz IS NULL
    OR (user_created_at, user_id) <
       (
         sqlc.narg(cursor_created_at)::timestamptz,
         sqlc.arg(cursor_user_id)::integer
       )
  )
ORDER BY user_created_at DESC, user_id DESC
LIMIT sqlc.arg(page_limit);

-- name: ListUsersKeysetIDAsc :many
SELECT user_id, user_uuid, user_email, user_password, user_fullname, user_age, user_status, user_level, user_deleted_at, user_created_at, user_updated_at
FROM users
WHERE user_deleted_at IS NULL
  AND (
    sqlc.arg(search)::text = ''
    OR user_email ILIKE '%' || sqlc.arg(search)::text || '%'
    OR user_fullname ILIKE '%' || sqlc.arg(search)::text || '%'
  )
  AND (
    sqlc.arg(cursor_user_id)::integer = 0
    OR user_id > sqlc.arg(cursor_user_id)::integer
  )
ORDER BY user_id ASC
LIMIT sqlc.arg(page_limit);

-- name: ListUsersKeysetIDDesc :many
SELECT user_id, user_uuid, user_email, user_password, user_fullname, user_age, user_status, user_level, user_deleted_at, user_created_at, user_updated_at
FROM users
WHERE user_deleted_at IS NULL
  AND (
    sqlc.arg(search)::text = ''
    OR user_email ILIKE '%' || sqlc.arg(search)::text || '%'
    OR user_fullname ILIKE '%' || sqlc.arg(search)::text || '%'
  )
  AND (
    sqlc.arg(cursor_user_id)::integer = 0
    OR user_id < sqlc.arg(cursor_user_id)::integer
  )
ORDER BY user_id DESC
LIMIT sqlc.arg(page_limit);

-- name: ListUsersUserCreatedAtAsc :many
SELECT user_id, user_uuid, user_email, user_password, user_fullname, user_age, user_status, user_level, user_deleted_at, user_created_at, user_updated_at
FROM users
WHERE user_deleted_at IS NULL
AND (
    sqlc.narg(search)::TEXT IS NULL
    OR sqlc.narg(search)::TEXT = ''
    OR user_email ILIKE '%' || sqlc.narg(search) || '%'
    OR user_fullname ILIKE '%' || sqlc.narg(search) || '%'
)
ORDER BY user_created_at ASC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: ListUsersUserCreatedAtDesc :many
SELECT user_id, user_uuid, user_email, user_password, user_fullname, user_age, user_status, user_level, user_deleted_at, user_created_at, user_updated_at
FROM users
WHERE user_deleted_at IS NULL
AND (
    sqlc.narg(search)::TEXT IS NULL
    OR sqlc.narg(search)::TEXT = ''
    OR user_email ILIKE '%' || sqlc.narg(search) || '%'
    OR user_fullname ILIKE '%' || sqlc.narg(search) || '%'
)
ORDER BY user_created_at DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: ListUsersUserIdAsc :many

SELECT user_id, user_uuid, user_email, user_password, user_fullname, user_age, user_status, user_level, user_deleted_at, user_created_at, user_updated_at
FROM users
WHERE user_deleted_at IS NULL
AND (
    sqlc.narg(search)::TEXT IS NULL
    OR sqlc.narg(search)::TEXT = ''
    OR user_email ILIKE '%' || sqlc.narg(search) || '%'
    OR user_fullname ILIKE '%' || sqlc.narg(search) || '%'
)
ORDER BY user_id ASC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: ListUsersUserIdDesc :many

SELECT user_id, user_uuid, user_email, user_password, user_fullname, user_age, user_status, user_level, user_deleted_at, user_created_at, user_updated_at
FROM users
WHERE user_deleted_at IS NULL
AND (
    sqlc.narg(search)::TEXT IS NULL
    OR sqlc.narg(search)::TEXT = ''
    OR user_email ILIKE '%' || sqlc.narg(search) || '%'
    OR user_fullname ILIKE '%' || sqlc.narg(search) || '%'
)
ORDER BY user_id DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: ListUsersV2UserCreatedAtAsc :many
SELECT user_id, user_uuid, user_email, user_password, user_fullname, user_age, user_status, user_level, user_deleted_at, user_created_at, user_updated_at
FROM users
WHERE (
    sqlc.arg(search)::text = ''
    OR user_email ILIKE '%' || sqlc.arg(search)::text || '%'
    OR user_fullname ILIKE '%' || sqlc.arg(search)::text || '%'
)
AND sqlc.arg(deleted)::boolean = (user_deleted_at IS NOT NULL)
ORDER BY user_created_at ASC
LIMIT sqlc.arg(page_limit)
OFFSET sqlc.arg(page_offset);

-- name: ListUsersV2UserCreatedAtDesc :many
SELECT user_id, user_uuid, user_email, user_password, user_fullname, user_age, user_status, user_level, user_deleted_at, user_created_at, user_updated_at
FROM users
WHERE (
    sqlc.arg(search)::text = ''
    OR user_email ILIKE '%' || sqlc.arg(search)::text || '%'
    OR user_fullname ILIKE '%' || sqlc.arg(search)::text || '%'
)
AND sqlc.arg(deleted)::boolean = (user_deleted_at IS NOT NULL)
ORDER BY user_created_at DESC, user_id DESC
LIMIT sqlc.arg(page_limit)
OFFSET sqlc.arg(page_offset);

-- name: ListUsersV2UserIDAsc :many
SELECT user_id, user_uuid, user_email, user_password, user_fullname, user_age, user_status, user_level, user_deleted_at, user_created_at, user_updated_at
FROM users
WHERE (
    sqlc.arg(search)::text = ''
    OR user_email ILIKE '%' || sqlc.arg(search)::text || '%'
    OR user_fullname ILIKE '%' || sqlc.arg(search)::text || '%'
)
AND sqlc.arg(deleted)::boolean = (user_deleted_at IS NOT NULL)
ORDER BY user_id ASC
LIMIT sqlc.arg(page_limit)
OFFSET sqlc.arg(page_offset);

-- name: ListUsersV2UserIDDesc :many
SELECT user_id, user_uuid, user_email, user_password, user_fullname, user_age, user_status, user_level, user_deleted_at, user_created_at, user_updated_at
FROM users
WHERE (
    sqlc.arg(search)::text = ''
    OR user_email ILIKE '%' || sqlc.arg(search)::text || '%'
    OR user_fullname ILIKE '%' || sqlc.arg(search)::text || '%'
)
AND sqlc.arg(deleted)::boolean = (user_deleted_at IS NOT NULL)
ORDER BY user_id DESC
LIMIT sqlc.arg(page_limit)
OFFSET sqlc.arg(page_offset);

-- name: RestoreUser :one
UPDATE users
SET
    user_deleted_at = NULL
WHERE
    user_uuid = sqlc.arg(user_uuid)::uuid
    AND user_deleted_at IS NOT NULL
RETURNING user_id, user_uuid, user_email, user_password,
          user_fullname, user_age, user_status, user_level,
          user_deleted_at, user_created_at, user_updated_at;

-- name: SoftDeleteUser :one
UPDATE users
SET
    user_deleted_at = now()
WHERE
    user_uuid = sqlc.arg(user_uuid)::uuid
    AND user_deleted_at IS NULL
RETURNING user_id, user_uuid, user_email, user_password,
          user_fullname, user_age, user_status, user_level,
          user_deleted_at, user_created_at, user_updated_at;

-- name: TrashUser :one
DELETE FROM users
WHERE
    user_uuid = sqlc.arg(user_uuid)::uuid
    AND user_deleted_at IS NOT NULL
RETURNING user_id, user_uuid, user_email, user_password,
          user_fullname, user_age, user_status, user_level,
          user_deleted_at, user_created_at, user_updated_at;
        
-- name: UpdatePassword :one
UPDATE users
SET user_password = sqlc.arg(user_password)
WHERE
    user_uuid = sqlc.arg(user_uuid)::uuid
    AND user_deleted_at IS NULL
RETURNING user_id, user_uuid, user_email, user_password,
          user_fullname, user_age, user_status, user_level,
          user_deleted_at, user_created_at, user_updated_at;
        
-- name: UpdateUser :one
UPDATE users
SET
    user_password = COALESCE(sqlc.narg(user_password), user_password),
    user_fullname = COALESCE(sqlc.narg(user_fullname), user_fullname),
    user_age = COALESCE(sqlc.narg(user_age), user_age),
    user_status = COALESCE(sqlc.narg(user_status), user_status),
    user_level = COALESCE(sqlc.narg(user_level), user_level)
WHERE
    user_uuid = sqlc.arg(user_uuid)::uuid
    AND user_deleted_at IS NULL
RETURNING user_id, user_uuid, user_email, user_password, user_fullname, user_age, user_status, user_level, user_deleted_at, user_created_at, user_updated_at;
