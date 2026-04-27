-- name: CreateBulkDiscountTier :one
INSERT INTO
  bulk_discount_tiers (
    product_id,
    category_id,
    min_quantity,
    discount_type,
    discount_value
  )
VALUES
  ($1, $2, $3, $4, $5)
RETURNING
  id AS bulk_discount_tier_id,
  product_id,
  category_id,
  min_quantity,
  discount_type,
  discount_value,
  is_active,
  created_at,
  updated_at;

-- name: GetBulkDiscountTierById :one
SELECT
  bdt.id AS bulk_discount_tier_id,
  bdt.product_id,
  bdt.category_id,
  bdt.min_quantity,
  bdt.discount_type,
  bdt.discount_value,
  bdt.is_active,
  bdt.created_at,
  bdt.updated_at
FROM
  bulk_discount_tiers bdt
WHERE
  bdt.id = sqlc.arg ('bulk_discount_tier_id')
  AND bdt.deleted_at IS NULL;

-- name: ListBulkDiscountTiers :many
SELECT
  bdt.id AS bulk_discount_tier_id,
  bdt.product_id,
  bdt.category_id,
  bdt.min_quantity,
  bdt.discount_type,
  bdt.discount_value,
  bdt.is_active,
  bdt.created_at,
  bdt.updated_at
FROM
  bulk_discount_tiers bdt
WHERE
  (
    sqlc.narg ('product_id')::uuid IS NULL
    OR bdt.product_id = sqlc.narg ('product_id')::uuid
  )
  AND (
    sqlc.narg ('category_id')::uuid IS NULL
    OR bdt.category_id = sqlc.narg ('category_id')::uuid
  )
  AND bdt.deleted_at IS NULL
ORDER BY
  bdt.min_quantity ASC
LIMIT
  sqlc.arg ('limit')::BIGINT
OFFSET
  sqlc.arg ('offset')::BIGINT;

-- name: CountBulkDiscountTiers :one
SELECT
  COUNT(*)
FROM
  bulk_discount_tiers bdt
WHERE
  (
    sqlc.narg ('product_id')::uuid IS NULL
    OR bdt.product_id = sqlc.narg ('product_id')::uuid
  )
  AND (
    sqlc.narg ('category_id')::uuid IS NULL
    OR bdt.category_id = sqlc.narg ('category_id')::uuid
  )
  AND bdt.deleted_at IS NULL;

-- name: UpdateBulkDiscountTier :one
UPDATE bulk_discount_tiers
SET
  min_quantity = COALESCE(sqlc.narg ('min_quantity'), min_quantity),
  discount_value = COALESCE(sqlc.narg ('discount_value'), discount_value),
  is_active = COALESCE(sqlc.narg ('is_active'), is_active)
WHERE
  id = sqlc.arg ('bulk_discount_tier_id')
  AND deleted_at IS NULL
RETURNING
  id AS bulk_discount_tier_id,
  product_id,
  category_id,
  min_quantity,
  discount_type,
  discount_value,
  is_active,
  created_at,
  updated_at;

-- name: DeleteBulkDiscountTier :exec
UPDATE bulk_discount_tiers
SET
  deleted_at = NOW()
WHERE
  id = sqlc.arg ('bulk_discount_tier_id')
  AND deleted_at IS NULL;

-- name: GetBulkDiscountTiersForProduct :many
SELECT
  bdt.id AS bulk_discount_tier_id,
  bdt.product_id,
  bdt.category_id,
  bdt.min_quantity,
  bdt.discount_type,
  bdt.discount_value,
  bdt.is_active,
  bdt.created_at,
  bdt.updated_at
FROM
  bulk_discount_tiers bdt
WHERE
  bdt.is_active = TRUE
  AND bdt.deleted_at IS NULL
  AND (
    bdt.product_id = sqlc.arg ('product_id')::uuid
    OR bdt.category_id IN (
      SELECT
        c2.id
      FROM
        products p
        INNER JOIN categories c ON c.id = p.category_id
        INNER JOIN categories c2 ON c.path <@ c2.path
      WHERE
        p.id = sqlc.arg ('product_id')::uuid
    )
  )
ORDER BY
  bdt.min_quantity ASC;

-- name: GetBestBulkDiscountForProduct :one
SELECT
  bdt.id AS bulk_discount_tier_id,
  bdt.product_id,
  bdt.category_id,
  bdt.min_quantity,
  bdt.discount_type,
  bdt.discount_value,
  bdt.is_active,
  bdt.created_at,
  bdt.updated_at
FROM
  bulk_discount_tiers bdt
WHERE
  bdt.is_active = TRUE
  AND bdt.deleted_at IS NULL
  AND bdt.min_quantity <= sqlc.arg ('quantity')::BIGINT
  AND (
    bdt.product_id = sqlc.arg ('product_id')::uuid
    OR bdt.category_id IN (
      SELECT
        c2.id
      FROM
        products p
        INNER JOIN categories c ON c.id = p.category_id
        INNER JOIN categories c2 ON c.path <@ c2.path
      WHERE
        p.id = sqlc.arg ('product_id')::uuid
    )
  )
ORDER BY
  bdt.min_quantity DESC
LIMIT
  1;
