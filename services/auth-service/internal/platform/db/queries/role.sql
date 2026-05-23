-- name: ListRoles :many
SELECT
  r.id AS role_id,
  r.code,
  r.name,
  r.description,
  r.is_system,
  r.is_active,
  r.created_by,
  r.updated_by,
  r.deleted_by,
  r.created_at,
  r.updated_at,
  r.deleted_at,
  CASE
    WHEN sqlc.narg('include_permission_count')::BOOLEAN THEN COUNT(rp.permission_id)::BIGINT
    ELSE 0::BIGINT
  END AS permission_count
FROM
  roles r
  LEFT JOIN role_permissions rp ON rp.role_id = r.id
WHERE
  r.deleted_at IS NULL
  AND (
    sqlc.narg ('code')::TEXT IS NULL
    OR r.code = sqlc.narg ('code')::TEXT
  )
  AND (
    sqlc.narg ('is_active')::BOOLEAN IS NULL
    OR r.is_active = sqlc.narg ('is_active')::BOOLEAN
  )
  AND (
    sqlc.narg ('search')::TEXT IS NULL
    OR r.name ILIKE '%' || sqlc.narg ('search')::TEXT || '%'
    OR r.description ILIKE '%' || sqlc.narg ('search')::TEXT || '%'
    OR r.code::TEXT ILIKE '%' || sqlc.narg ('search')::TEXT || '%'
  )
GROUP BY
  r.id
ORDER BY
  CASE
    WHEN sqlc.narg('order_by')::TEXT = 'name'
    AND sqlc.narg('order_dir')::TEXT = 'asc' THEN r.name
  END ASC,
  CASE
    WHEN sqlc.narg('order_by')::TEXT = 'name'
    AND sqlc.narg('order_dir')::TEXT = 'desc' THEN r.name
  END DESC,
  CASE
    WHEN sqlc.narg('order_by')::TEXT = 'created_at'
    AND sqlc.narg('order_dir')::TEXT = 'asc' THEN r.created_at
  END ASC,
  CASE
    WHEN sqlc.narg('order_by')::TEXT = 'created_at'
    AND sqlc.narg('order_dir')::TEXT = 'desc' THEN r.created_at
  END DESC,
  r.created_at DESC
LIMIT
  sqlc.narg('limit_value')::BIGINT
OFFSET
  sqlc.narg('offset_value')::BIGINT;

-- name: CountRoles :one
SELECT
  COUNT(*)::BIGINT
FROM
  roles r
WHERE
  r.deleted_at IS NULL
  AND (
    sqlc.narg ('code')::TEXT IS NULL
    OR r.code = sqlc.narg ('code')::TEXT
  )
  AND (
    sqlc.narg ('is_active')::BOOLEAN IS NULL
    OR r.is_active = sqlc.narg ('is_active')::BOOLEAN
  )
  AND (
    sqlc.narg ('search')::TEXT IS NULL
    OR r.name ILIKE '%' || sqlc.narg ('search')::TEXT || '%'
    OR r.description ILIKE '%' || sqlc.narg ('search')::TEXT || '%'
    OR r.code::TEXT ILIKE '%' || sqlc.narg ('search')::TEXT || '%'
  );

-- name: CreateRole :one
INSERT INTO
  roles (
    code,
    name,
    description,
    is_system,
    is_active,
    created_by,
    updated_by
  )
VALUES
  (
    sqlc.narg('code')::TEXT,
    sqlc.narg('name')::TEXT,
    sqlc.narg ('description')::TEXT,
    sqlc.narg('is_system')::BOOLEAN,
    sqlc.narg('is_active')::BOOLEAN,
    sqlc.narg ('created_by')::UUID,
    sqlc.narg ('updated_by')::UUID
  )
RETURNING
  id AS role_id,
  code,
  name,
  description,
  is_system,
  is_active,
  created_by,
  updated_by,
  deleted_by,
  created_at,
  updated_at,
  deleted_at;

-- name: GetRoleById :one
SELECT
  id AS role_id,
  code,
  name,
  description,
  is_system,
  is_active,
  created_by,
  updated_by,
  deleted_by,
  created_at,
  updated_at,
  deleted_at
FROM
  roles
WHERE
  id = sqlc.narg('role_id')::UUID
  AND deleted_at IS NULL;

-- name: GetRoleByCode :one
SELECT
  id AS role_id,
  code,
  name,
  description,
  is_system,
  is_active,
  created_by,
  updated_by,
  deleted_by,
  created_at,
  updated_at,
  deleted_at
FROM
  roles
WHERE
  code = sqlc.narg('code')::TEXT
  AND deleted_at IS NULL;

-- name: UpdateRole :one
UPDATE roles
SET
  name = COALESCE(sqlc.narg ('name')::TEXT, name),
  description = COALESCE(sqlc.narg ('description')::TEXT, description),
  is_active = COALESCE(sqlc.narg ('is_active')::BOOLEAN, is_active),
  updated_by = sqlc.narg ('updated_by')::UUID
WHERE
  id = sqlc.narg('role_id')::UUID
  AND deleted_at IS NULL
  AND is_system = FALSE
RETURNING
  id AS role_id,
  code,
  name,
  description,
  is_system,
  is_active,
  created_by,
  updated_by,
  deleted_by,
  created_at,
  updated_at,
  deleted_at;

-- name: SoftDeleteRole :execrows
UPDATE roles
SET
  deleted_at = NOW(),
  deleted_by = sqlc.narg ('deleted_by')::UUID,
  is_active = FALSE
WHERE
  id = sqlc.narg('role_id')::UUID
  AND deleted_at IS NULL
  AND is_system = FALSE;

-- name: RestoreRole :one
UPDATE roles
SET
  deleted_at = NULL,
  deleted_by = NULL,
  is_active = TRUE,
  updated_by = sqlc.narg ('updated_by')::UUID
WHERE
  id = sqlc.narg('role_id')::UUID
  AND deleted_at IS NOT NULL
RETURNING
  id AS role_id,
  code,
  name,
  description,
  is_system,
  is_active,
  created_by,
  updated_by,
  deleted_by,
  created_at,
  updated_at,
  deleted_at;

-- name: CountUsersByRoleId :one
SELECT
  COUNT(*)::BIGINT
FROM
  users
WHERE
  role_id = sqlc.narg('role_id')::UUID
  AND deleted_at IS NULL;

-- name: CountActiveSuperAdmins :one
SELECT
  COUNT(*)::BIGINT
FROM
  users u
  JOIN roles r ON r.id = u.role_id
WHERE
  r.code = 'SUPER_ADMIN'::TEXT
  AND r.is_active = TRUE
  AND r.deleted_at IS NULL
  AND u.deleted_at IS NULL;

-- name: ListUsersByRole :many
SELECT
  u.id AS user_id,
  u.email,
  u.name,
  u.avatar,
  u.role_id,
  r.code AS role_code,
  u.created_at,
  u.updated_at
FROM
  users u
  JOIN roles r ON r.id = u.role_id
WHERE
  u.role_id = sqlc.narg('role_id')::UUID
  AND u.deleted_at IS NULL
ORDER BY
  u.created_at DESC
LIMIT
  sqlc.narg('limit_value')::BIGINT
OFFSET
  sqlc.narg('offset_value')::BIGINT;

-- name: CountListUsersByRole :one
SELECT
  COUNT(*)::BIGINT
FROM
  users
WHERE
  role_id = sqlc.narg('role_id')::UUID
  AND deleted_at IS NULL;

-- name: AssignUserRole :one
WITH
  updated_user AS (
    UPDATE users
    SET
      role_id = sqlc.narg('role_id')::UUID
    WHERE
      id = sqlc.narg('user_id')::UUID
      AND deleted_at IS NULL
    RETURNING
      id AS user_id,
      email,
      name,
      avatar,
      role_id,
      created_at,
      updated_at
  )
SELECT
  u.user_id,
  u.email,
  u.name,
  u.avatar,
  u.role_id,
  r.code AS role_code,
  u.created_at,
  u.updated_at
FROM
  updated_user u
  JOIN roles r ON r.id = u.role_id;

-- name: GetUserRole :one
SELECT
  u.id AS user_id,
  u.role_id,
  r.code AS role_code,
  r.is_active AS role_is_active
FROM
  users u
  JOIN roles r ON r.id = u.role_id
WHERE
  u.id = sqlc.narg('user_id')::UUID
  AND u.deleted_at IS NULL
  AND r.deleted_at IS NULL;
