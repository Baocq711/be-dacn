-- name: CreateUser :one
INSERT INTO
  users (email, name, role_id)
VALUES
  ($1, $2, $3)
ON CONFLICT (email) DO UPDATE
SET
  email = EXCLUDED.email
RETURNING
  id AS user_id,
  role_id;

-- name: CheckUserExistsByEmail :one
-- Kiểm tra xem email đã tồn tại chưa (tránh lỗi duplicate key hoảng loạn)
SELECT
  EXISTS (
    SELECT
      1
    FROM
      users u
      JOIN auth a ON u.id = a.user_id
    WHERE
      u.email = $1
      AND a.provider = $2
      AND u.deleted_at IS NULL
  );

-- name: GetUserById :one
SELECT
  u.id AS user_id,
  u.email,
  u.name,
  u.phone,
  u.avatar,
  u.date_of_birth,
  u.gender,
  u.email_verified,
  u.phone_verified,
  u.role_id,
  r.code AS role_code,
  r.name AS role_name,
  u.created_at,
  u.updated_at
FROM
  users u
  JOIN roles r ON r.id = u.role_id
WHERE
  u.id = sqlc.arg (user_id)
  AND u.deleted_at IS NULL;

-- name: UpdateUserById :one
UPDATE users
SET
  name = COALESCE(sqlc.narg ('name'), name),
  phone = COALESCE(sqlc.narg ('phone'), phone),
  date_of_birth = COALESCE(sqlc.narg ('date_of_birth'), date_of_birth),
  gender = COALESCE(sqlc.narg ('gender'), gender)
WHERE
  id = sqlc.arg (user_id)
  AND deleted_at IS NULL
RETURNING
  id AS user_id,
  email,
  name,
  phone,
  avatar,
  date_of_birth,
  gender,
  email_verified,
  phone_verified,
  created_at,
  updated_at;

-- name: UpdateUserAvatar :one
UPDATE users
SET
  avatar = $1
WHERE
  id = sqlc.arg (user_id)
  AND deleted_at IS NULL
RETURNING
  avatar;

-- name: ListUsers :many
SELECT
  u.id AS user_id,
  u.email,
  u.name,
  u.phone,
  u.avatar,
  u.date_of_birth,
  u.gender,
  u.email_verified,
  u.phone_verified,
  u.role_id,
  r.code AS role_code,
  r.name AS role_name,
  u.created_at,
  u.updated_at
FROM
  users u
  JOIN roles r ON r.id = u.role_id
WHERE
  (
    sqlc.narg ('search')::text IS NULL
    OR u.email ILIKE '%' || sqlc.narg ('search') || '%'
    OR u.name ILIKE '%' || sqlc.narg ('search') || '%'
  )
  AND (
    sqlc.narg ('role_id')::uuid IS NULL
    OR u.role_id = sqlc.narg ('role_id')
  )
  AND u.deleted_at IS NULL
ORDER BY
  u.created_at DESC
LIMIT
  sqlc.arg ('limit')::BIGINT
OFFSET
  sqlc.arg ('offset')::BIGINT;

-- name: CountUsers :one
SELECT
  COUNT(*)
FROM
  users
WHERE
  (
    sqlc.narg ('search')::text IS NULL
    OR email ILIKE '%' || sqlc.narg ('search') || '%'
    OR name ILIKE '%' || sqlc.narg ('search') || '%'
  )
  AND (
    sqlc.narg ('role_id')::uuid IS NULL
    OR role_id = sqlc.narg ('role_id')
  )
  AND deleted_at IS NULL;

-- name: AdminUpdateUserById :one
UPDATE users
SET
  name = COALESCE(sqlc.narg ('name'), name),
  phone = COALESCE(sqlc.narg ('phone'), phone),
  date_of_birth = COALESCE(
    sqlc.narg ('date_of_birth'),
    date_of_birth
  ),
  gender = COALESCE(sqlc.narg ('gender'), gender),
  email_verified = COALESCE(
    sqlc.narg ('email_verified'),
    email_verified
  ),
  phone_verified = COALESCE(
    sqlc.narg ('phone_verified'),
    phone_verified
  )
WHERE
  id = sqlc.arg ('user_id')
  AND deleted_at IS NULL
RETURNING
  id AS user_id,
  email,
  name,
  phone,
  avatar,
  date_of_birth,
  gender,
  email_verified,
  phone_verified,
  role_id,
  created_at,
  updated_at;

-- name: SoftDeleteUser :exec
UPDATE users
SET
  deleted_at = NOW()
WHERE
  id = sqlc.arg ('user_id')
  AND deleted_at IS NULL;

-- name: AdminCreateUser :one
WITH created_user AS (
  INSERT INTO users (
    email,
    name,
    phone,
    date_of_birth,
    gender,
    role_id,
    email_verified,
    phone_verified
  )
  VALUES (
    sqlc.arg('email'),
    sqlc.narg('name'),
    sqlc.narg('phone'),
    sqlc.narg('date_of_birth'),
    sqlc.narg('gender'),
    sqlc.arg('role_id'),
    COALESCE(sqlc.narg('email_verified')::boolean, false),
    COALESCE(sqlc.narg('phone_verified')::boolean, false)
  )
  RETURNING
    id,
    email,
    name,
    phone,
    avatar,
    date_of_birth,
    gender,
    email_verified,
    phone_verified,
    role_id,
    created_at,
    updated_at
)
SELECT
  u.id AS user_id,
  u.email,
  u.name,
  u.phone,
  u.avatar,
  u.date_of_birth,
  u.gender,
  u.email_verified,
  u.phone_verified,
  u.role_id,
  r.code AS role_code,
  r.name AS role_name,
  u.created_at,
  u.updated_at
FROM created_user u
JOIN roles r ON r.id = u.role_id;

-- name: GetRoleNameCodeById :one
SELECT
  code,
  name
FROM
  roles
WHERE
  id = sqlc.arg ('role_id');
