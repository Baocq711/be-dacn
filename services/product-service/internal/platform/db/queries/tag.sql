-- name: CreateTag :one
INSERT INTO
  tags (name, slug, description, icon, color)
VALUES
  ($1, $2, $3, $4, $5)
RETURNING
  id AS tag_id,
  name,
  slug,
  description,
  icon,
  color,
  is_active,
  created_at,
  updated_at;

-- name: GetTagById :one
SELECT
  id AS tag_id,
  name,
  slug,
  description,
  icon,
  color,
  is_active,
  created_at,
  updated_at
FROM
  tags
WHERE
  id = sqlc.arg ('tag_id')
  AND deleted_at IS NULL;

-- name: GetTagBySlug :one
SELECT
  id AS tag_id,
  name,
  slug,
  description,
  icon,
  color,
  is_active,
  created_at,
  updated_at
FROM
  tags
WHERE
  slug = $1
  AND deleted_at IS NULL;

-- name: ListTags :many
SELECT
  id AS tag_id,
  name,
  slug,
  description,
  icon,
  color,
  is_active,
  created_at,
  updated_at
FROM
  tags
WHERE
  (
    sqlc.narg ('search')::text IS NULL
    OR name ILIKE '%' || sqlc.narg ('search') || '%'
  )
  AND deleted_at IS NULL
ORDER BY
  CASE
    WHEN sqlc.narg ('order_by')::text = 'name'
    AND sqlc.narg ('order')::text = 'asc' THEN name
  END ASC,
  CASE
    WHEN sqlc.narg ('order_by')::text = 'name'
    AND sqlc.narg ('order')::text = 'desc' THEN name
  END DESC,
  CASE
    WHEN sqlc.narg ('order_by')::text = 'updated_at'
    AND sqlc.narg ('order')::text = 'asc' THEN updated_at
  END ASC,
  CASE
    WHEN sqlc.narg ('order_by')::text = 'updated_at'
    AND sqlc.narg ('order')::text = 'desc' THEN updated_at
  END DESC,
  created_at DESC
LIMIT
  sqlc.arg ('limit')::BIGINT
OFFSET
  sqlc.arg ('offset')::BIGINT;

-- name: CountTags :one
SELECT
  COUNT(*)
FROM
  tags
WHERE
  (
    sqlc.narg ('search')::text IS NULL
    OR name ILIKE '%' || sqlc.narg ('search') || '%'
  )
  AND deleted_at IS NULL;

-- name: CheckTagSlugExists :one
SELECT
  EXISTS (
    SELECT
      1
    FROM
      tags
    WHERE
      slug = $1
      AND deleted_at IS NULL
  );

-- name: UpdateTag :one
UPDATE tags
SET
  name = COALESCE(sqlc.narg ('name'), name),
  slug = COALESCE(sqlc.narg ('slug'), slug),
  description = COALESCE(sqlc.narg ('description'), description),
  icon = COALESCE(sqlc.narg ('icon'), icon),
  color = COALESCE(sqlc.narg ('color'), color),
  is_active = COALESCE(sqlc.narg ('is_active'), is_active)
WHERE
  id = sqlc.arg ('tag_id')
  AND deleted_at IS NULL
RETURNING
  id AS tag_id,
  name,
  slug,
  description,
  icon,
  color,
  is_active,
  created_at,
  updated_at;

-- name: DeleteTag :exec
UPDATE tags
SET
  deleted_at = NOW()
WHERE
  id = sqlc.arg ('tag_id')
  AND deleted_at IS NULL;

-- name: AddProductTag :exec
INSERT INTO
  product_tags (product_id, tag_id)
VALUES
  ($1, $2)
ON CONFLICT (product_id, tag_id) DO NOTHING;

-- name: RemoveProductTag :exec
DELETE FROM product_tags
WHERE
  product_id = $1
  AND tag_id = $2;

-- name: ListTagsByProductId :many
SELECT
  t.id AS tag_id,
  t.name,
  t.slug,
  t.description,
  t.icon,
  t.color,
  t.is_active,
  t.created_at,
  t.updated_at
FROM
  tags t
  INNER JOIN product_tags pt ON pt.tag_id = t.id
WHERE
  pt.product_id = $1
  AND t.deleted_at IS NULL
ORDER BY
  t.name ASC;

-- name: CheckProductTagExists :one
SELECT
  EXISTS (
    SELECT
      1
    FROM
      product_tags
    WHERE
      product_id = $1
      AND tag_id = $2
  );
