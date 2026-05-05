-- name: ListPermissionsByRoleId :many
SELECT
  p.id AS permission_id,
  p.code,
  p.resource,
  p.action,
  p.name,
  p.description,
  p.is_system,
  p.is_active,
  p.created_by,
  p.updated_by,
  p.deleted_by,
  p.created_at,
  p.updated_at,
  p.deleted_at
FROM
  role_permissions rp
  JOIN permissions p ON p.id = rp.permission_id
WHERE
  rp.role_id = sqlc.arg (role_id)
  AND p.deleted_at IS NULL
  AND p.is_active = TRUE
ORDER BY
  p.resource ASC,
  p.action ASC;

-- name: ListPermissionCodesByRoleId :many
SELECT
  p.code
FROM
  role_permissions rp
  JOIN permissions p ON p.id = rp.permission_id
  JOIN roles r ON r.id = rp.role_id
WHERE
  rp.role_id = sqlc.arg (role_id)
  AND r.deleted_at IS NULL
  AND r.is_active = TRUE
  AND p.deleted_at IS NULL
  AND p.is_active = TRUE
ORDER BY
  p.code ASC;

-- name: CountRolePermissionsByCodes :one
SELECT
  COUNT(DISTINCT p.code)::BIGINT
FROM
  role_permissions rp
  JOIN permissions p ON p.id = rp.permission_id
  JOIN roles r ON r.id = rp.role_id
WHERE
  rp.role_id = sqlc.arg (role_id)
  AND p.code = ANY (sqlc.arg (codes)::TEXT[])
  AND r.deleted_at IS NULL
  AND r.is_active = TRUE
  AND p.deleted_at IS NULL
  AND p.is_active = TRUE;

-- name: AddRolePermissions :batchone
INSERT INTO
  role_permissions (role_id, permission_id)
VALUES
  ($1, $2)
RETURNING
  role_id,
  permission_id;

-- name: DeleteRolePermissionsByRoleId :execrows
DELETE FROM role_permissions
WHERE
  role_id = sqlc.arg (role_id);

-- name: DeleteRolePermissionsByPermissionId :execrows
DELETE FROM role_permissions
WHERE
  permission_id = sqlc.arg (permission_id);

-- name: ListRoleIdsByPermissionId :many
SELECT
  rp.role_id
FROM
  role_permissions rp
WHERE
  rp.permission_id = sqlc.arg (permission_id);
