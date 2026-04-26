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
  updated_at
FROM
  users
WHERE
  id = sqlc.arg (user_id)
  AND deleted_at IS NULL;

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
