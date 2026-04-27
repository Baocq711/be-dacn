-- name: GetCategoryById :one
SELECT
  id AS category_id,
  name,
  slug,
  path,
  level::BIGINT AS level,
  is_active,
  created_at,
  updated_at
FROM
  categories
WHERE
  id = sqlc.arg ('category_id')
  AND deleted_at IS NULL;

-- name: GetCategoryBySlug :one
SELECT
  id AS category_id,
  name,
  slug,
  path,
  level::BIGINT AS level,
  is_active,
  created_at,
  updated_at
FROM
  categories
WHERE
  slug = sqlc.arg ('slug')
  AND deleted_at IS NULL;

-- name: ListCategories :many
SELECT
  id AS category_id,
  name,
  slug,
  path,
  level::BIGINT AS level,
  is_active,
  created_at,
  updated_at
FROM
  categories
WHERE
  (
    sqlc.narg ('search')::text IS NULL
    OR name ILIKE '%' || sqlc.narg ('search') || '%'
  )
  AND deleted_at IS NULL
ORDER BY
  path ASC,
  created_at DESC
LIMIT
  sqlc.arg ('limit')::BIGINT
OFFSET
  sqlc.arg ('offset')::BIGINT;

-- name: CountCategories :one
SELECT
  COUNT(*)
FROM
  categories
WHERE
  (
    sqlc.narg ('search')::text IS NULL
    OR name ILIKE '%' || sqlc.narg ('search') || '%'
  )
  AND deleted_at IS NULL;

-- name: CreateCategory :one
INSERT INTO
  categories (name, slug, path, level)
VALUES
  ($1, $2, $3, sqlc.narg ('level')::BIGINT)
RETURNING
  id AS category_id,
  name,
  slug,
  path,
  level::BIGINT AS level,
  is_active,
  created_at,
  updated_at;

-- name: CheckCategoryExistsById :one
SELECT
  EXISTS (
    SELECT
      1
    FROM
      categories
    WHERE
      id = sqlc.arg ('category_id')
      AND deleted_at IS NULL
  );

-- name: CheckCategoryExistsBySlug :one
SELECT
  EXISTS (
    SELECT
      1
    FROM
      categories
    WHERE
      slug = sqlc.arg ('slug')
      AND (
        sqlc.narg ('exclude_category_id')::UUID IS NULL
        OR id != sqlc.narg ('exclude_category_id')
      )
      AND deleted_at IS NULL
  );

-- name: UpdateCategory :one
UPDATE categories
SET
  name = COALESCE(sqlc.narg ('name'), name),
  slug = COALESCE(sqlc.narg ('slug'), slug),
  path = COALESCE(sqlc.narg ('path'), path),
  level = COALESCE(sqlc.narg ('level')::BIGINT, level),
  is_active = COALESCE(sqlc.narg ('is_active'), is_active)
WHERE
  id = sqlc.arg ('category_id')
  AND deleted_at IS NULL
RETURNING
  id AS category_id,
  name,
  slug,
  path,
  level::BIGINT AS level,
  is_active,
  created_at,
  updated_at;

-- name: UpdateDescendantPaths :exec
UPDATE categories
SET
  path = sqlc.arg ('new_path')::ltree || subpath (path, nlevel (sqlc.arg ('old_path')::ltree))
WHERE
  path <@ sqlc.arg ('old_path')::ltree
  AND id != sqlc.arg ('category_id')
  AND deleted_at IS NULL;

-- name: DeleteCategory :exec
UPDATE categories
SET
  deleted_at = NOW()
WHERE
  id = sqlc.arg ('category_id')
  AND deleted_at IS NULL;

-- name: CheckCategoryHasProducts :one
SELECT
  EXISTS (
    SELECT
      1
    FROM
      products
    WHERE
      category_id = sqlc.arg ('category_id')
      AND deleted_at IS NULL
  );

-- name: CheckCategoryHasChildren :one
SELECT
  EXISTS (
    SELECT
      1
    FROM
      categories c
    WHERE
      c.path <@ (
        SELECT
          c1.path
        FROM
          categories c1
        WHERE
          c1.id = sqlc.arg ('category_id')
      )
      AND c.id != sqlc.arg ('category_id')
      AND c.deleted_at IS NULL
  );

-- name: GetCategoryPathById :one
SELECT
  path
FROM
  categories
WHERE
  id = sqlc.arg ('category_id')
  AND deleted_at IS NULL;

-- name: GetCategoryPathBySlug :one
SELECT
  path
FROM
  categories
WHERE
  slug = sqlc.arg ('slug')
  AND deleted_at IS NULL;
