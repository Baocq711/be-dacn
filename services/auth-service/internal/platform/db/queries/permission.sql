-- name: ListPermissions :many
SELECT
  id AS permission_id,
  code,
  resource,
  action,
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
  permissions
WHERE
  deleted_at IS NULL
  AND (
    sqlc.narg ('resource')::TEXT IS NULL
    OR resource = sqlc.narg ('resource')::TEXT
  )
  AND (
    sqlc.narg ('action')::TEXT IS NULL
    OR action = sqlc.narg ('action')::TEXT
  )
  AND (
    sqlc.narg ('code')::TEXT IS NULL
    OR code = sqlc.narg ('code')::TEXT
  )
  AND (
    sqlc.narg ('is_active')::BOOLEAN IS NULL
    OR is_active = sqlc.narg ('is_active')::BOOLEAN
  )
  AND (
    sqlc.narg ('search')::TEXT IS NULL
    OR code ILIKE '%' || sqlc.narg ('search')::TEXT || '%'
    OR name ILIKE '%' || sqlc.narg ('search')::TEXT || '%'
    OR description ILIKE '%' || sqlc.narg ('search')::TEXT || '%'
  )
ORDER BY
  CASE
    WHEN sqlc.narg('order_by')::TEXT = 'code'
    AND sqlc.narg('order_dir')::TEXT = 'asc' THEN code
  END ASC,
  CASE
    WHEN sqlc.narg('order_by')::TEXT = 'code'
    AND sqlc.narg('order_dir')::TEXT = 'desc' THEN code
  END DESC,
  CASE
    WHEN sqlc.narg('order_by')::TEXT = 'created_at'
    AND sqlc.narg('order_dir')::TEXT = 'asc' THEN created_at
  END ASC,
  CASE
    WHEN sqlc.narg('order_by')::TEXT = 'created_at'
    AND sqlc.narg('order_dir')::TEXT = 'desc' THEN created_at
  END DESC,
  created_at DESC
LIMIT
  sqlc.arg('limit_value')::BIGINT
OFFSET
  sqlc.arg('offset_value')::BIGINT;

-- name: CountPermissions :one
SELECT
  COUNT(*)::BIGINT
FROM
  permissions
WHERE
  deleted_at IS NULL
  AND (
    sqlc.narg ('resource')::TEXT IS NULL
    OR resource = sqlc.narg ('resource')::TEXT
  )
  AND (
    sqlc.narg ('action')::TEXT IS NULL
    OR action = sqlc.narg ('action')::TEXT
  )
  AND (
    sqlc.narg ('code')::TEXT IS NULL
    OR code = sqlc.narg ('code')::TEXT
  )
  AND (
    sqlc.narg ('is_active')::BOOLEAN IS NULL
    OR is_active = sqlc.narg ('is_active')::BOOLEAN
  )
  AND (
    sqlc.narg ('search')::TEXT IS NULL
    OR code ILIKE '%' || sqlc.narg ('search')::TEXT || '%'
    OR name ILIKE '%' || sqlc.narg ('search')::TEXT || '%'
    OR description ILIKE '%' || sqlc.narg ('search')::TEXT || '%'
  );

-- name: CreatePermission :one
INSERT INTO
  permissions (
    resource,
    action,
    name,
    description,
    is_system,
    is_active,
    created_by,
    updated_by
  )
VALUES
  (
    sqlc.narg('resource')::TEXT,
    sqlc.narg('action')::TEXT,
    sqlc.narg('name')::TEXT,
    sqlc.narg ('description')::TEXT,
    sqlc.narg('is_system')::BOOLEAN,
    sqlc.narg('is_active')::BOOLEAN,
    sqlc.narg ('created_by')::UUID,
    sqlc.narg ('updated_by')::UUID
  )
RETURNING
  id AS permission_id,
  code,
  resource,
  action,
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

-- name: GetPermissionById :one
SELECT
  id AS permission_id,
  code,
  resource,
  action,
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
  permissions
WHERE
  id = sqlc.narg('permission_id')::UUID
  AND deleted_at IS NULL;

-- name: GetPermissionsByCodes :many
SELECT
  id AS permission_id,
  code,
  resource,
  action,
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
  permissions
WHERE
  code = ANY (sqlc.narg('codes')::TEXT[])
  AND deleted_at IS NULL;

-- name: UpdatePermission :one
UPDATE permissions
SET
  name = COALESCE(sqlc.narg ('name')::TEXT, name),
  description = COALESCE(sqlc.narg ('description')::TEXT, description),
  is_active = COALESCE(sqlc.narg ('is_active')::BOOLEAN, is_active),
  updated_by = sqlc.narg ('updated_by')::UUID
WHERE
  id = sqlc.narg('permission_id')::UUID
  AND deleted_at IS NULL
  AND is_system = FALSE
RETURNING
  id AS permission_id,
  code,
  resource,
  action,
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

-- name: SoftDeletePermission :execrows
UPDATE permissions
SET
  deleted_at = NOW(),
  deleted_by = sqlc.narg ('deleted_by')::UUID,
  is_active = FALSE
WHERE
  id = sqlc.narg('permission_id')::UUID
  AND deleted_at IS NULL
  AND is_system = FALSE;

-- name: RestorePermission :one
UPDATE permissions
SET
  deleted_at = NULL,
  deleted_by = NULL,
  is_active = TRUE,
  updated_by = sqlc.narg ('updated_by')::UUID
WHERE
  id = sqlc.narg('permission_id')::UUID
  AND deleted_at IS NOT NULL
RETURNING
  id AS permission_id,
  code,
  resource,
  action,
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
