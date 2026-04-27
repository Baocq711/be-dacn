-- name: GetAllProducts :many
SELECT
  p.id AS product_id,
  p.name,
  p.slug,
  p.base_price,
  p.images,
  p.is_active,
  p.created_at,
  p.updated_at
FROM
  products p
WHERE
  (
    sqlc.narg ('search')::text IS NULL
    OR p.name ILIKE '%' || sqlc.narg ('search') || '%'
  )
  AND (
    sqlc.narg ('category_id')::uuid IS NULL
    OR p.category_id = sqlc.narg ('category_id')::uuid
  )
  AND (
    sqlc.narg ('category_path')::ltree IS NULL
    OR p.category_id IN (
      SELECT
        c.id
      FROM
        categories c
      WHERE
        c.path <@ sqlc.narg ('category_path')::ltree
        AND c.deleted_at IS NULL
    )
  )
  AND p.deleted_at IS NULL
ORDER BY
  CASE
    WHEN sqlc.narg ('order_by')::text = 'base_price'
    AND sqlc.narg ('order')::text = 'asc' THEN p.base_price
  END ASC,
  CASE
    WHEN sqlc.narg ('order_by')::text = 'base_price'
    AND sqlc.narg ('order')::text = 'desc' THEN p.base_price
  END DESC,
  CASE
    WHEN sqlc.narg ('order_by')::text = 'slug'
    AND sqlc.narg ('order')::text = 'asc' THEN p.slug
  END ASC,
  CASE
    WHEN sqlc.narg ('order_by')::text = 'slug'
    AND sqlc.narg ('order')::text = 'desc' THEN p.slug
  END DESC,
  p.created_at DESC
LIMIT
  sqlc.arg ('limit')::BIGINT
OFFSET
  sqlc.arg ('offset')::BIGINT;

-- name: CountProducts :one
SELECT
  COUNT(*)
FROM
  products p
WHERE
  (
    sqlc.narg ('search')::text IS NULL
    OR p.name ILIKE '%' || sqlc.narg ('search') || '%'
  )
  AND (
    sqlc.narg ('category_id')::uuid IS NULL
    OR p.category_id = sqlc.narg ('category_id')::uuid
  )
  AND (
    sqlc.narg ('category_path')::ltree IS NULL
    OR p.category_id IN (
      SELECT
        c.id
      FROM
        categories c
      WHERE
        c.path <@ sqlc.narg ('category_path')::ltree
        AND c.deleted_at IS NULL
    )
  )
  AND p.deleted_at IS NULL;

-- name: CreateProduct :one
INSERT INTO
  products (
    id,
    category_id,
    name,
    slug,
    description,
    base_price,
    attributes,
    images
  )
VALUES
  (
    sqlc.narg ('product_id')::uuid,
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7
  )
RETURNING
  id AS product_id,
  category_id,
  name,
  slug,
  description,
  base_price,
  attributes,
  images,
  is_active,
  created_at,
  updated_at;

-- name: CheckProductSlugExists :one
SELECT
  EXISTS (
    SELECT
      1
    FROM
      products
    WHERE
      slug = $1
      AND deleted_at IS NULL
  );

-- name: GetProductById :one
SELECT
  p.id AS product_id,
  p.category_id,
  p.name,
  p.slug,
  p.description,
  p.base_price,
  p.attributes,
  p.images,
  p.is_active,
  p.created_at,
  p.updated_at
FROM
  products p
WHERE
  p.id = sqlc.arg ('product_id')
  AND p.deleted_at IS NULL;

-- name: GetProductBySlug :one
SELECT
  p.id AS product_id,
  p.category_id,
  p.name,
  p.slug,
  p.description,
  p.base_price,
  p.attributes,
  p.images,
  p.is_active,
  p.created_at,
  p.updated_at
FROM
  products p
WHERE
  p.slug = $1
  AND p.deleted_at IS NULL;

-- name: UpdateProduct :one
UPDATE products
SET
  name = COALESCE(sqlc.narg ('name'), name),
  description = COALESCE(sqlc.narg ('description'), description),
  base_price = COALESCE(sqlc.narg ('base_price'), base_price),
  attributes = COALESCE(sqlc.narg ('attributes'), attributes),
  images = COALESCE(sqlc.narg ('images'), images),
  category_id = COALESCE(sqlc.narg ('category_id'), category_id),
  is_active = COALESCE(sqlc.narg ('is_active'), is_active)
WHERE
  id = sqlc.arg ('product_id')
  AND deleted_at IS NULL
RETURNING
  id AS product_id,
  category_id,
  name,
  slug,
  description,
  base_price,
  attributes,
  images,
  is_active,
  created_at,
  updated_at;

-- name: DeleteProduct :exec
UPDATE products
SET
  deleted_at = NOW()
WHERE
  id = sqlc.arg ('product_id')
  AND deleted_at IS NULL;

-- name: CheckProductExists :one
SELECT
  EXISTS (
    SELECT
      1
    FROM
      products
    WHERE
      id = sqlc.arg ('product_id')
      AND deleted_at IS NULL
  );

-- name: GetProductsByIds :many
SELECT
  p.id AS product_id,
  p.category_id,
  p.name,
  p.slug,
  p.description,
  p.base_price,
  p.attributes,
  p.images,
  p.is_active,
  p.created_at,
  p.updated_at
FROM
  products p
WHERE
  p.id = ANY (sqlc.arg ('product_ids')::UUID[])
  AND p.deleted_at IS NULL
ORDER BY
  p.id;