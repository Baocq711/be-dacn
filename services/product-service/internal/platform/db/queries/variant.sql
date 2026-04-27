-- name: CreateVariant :one
INSERT INTO
  variants (
    product_id,
    sku,
    name,
    price,
    images,
    attributes,
    stock,
    low_stock_threshold,
    allow_pre_order
  )
VALUES
  ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING
  id AS variant_id,
  product_id,
  sku,
  name,
  price,
  images,
  attributes,
  created_at,
  updated_at,
  stock,
  reserved_stock,
  low_stock_threshold,
  allow_pre_order;

-- name: CheckSkuExists :one
SELECT
  EXISTS (
    SELECT
      1
    FROM
      variants
    WHERE
      sku = $1
      AND deleted_at IS NULL
  );

-- name: GetVariantById :one
SELECT
  id AS variant_id,
  product_id,
  sku,
  name,
  price,
  images,
  attributes,
  created_at,
  updated_at,
  stock,
  reserved_stock,
  low_stock_threshold,
  allow_pre_order
FROM
  variants
WHERE
  id = sqlc.arg ('variant_id')
  AND deleted_at IS NULL;

-- name: GetVariantBySku :one
SELECT
  id AS variant_id,
  product_id,
  sku,
  name,
  price,
  images,
  attributes,
  created_at,
  updated_at,
  stock,
  reserved_stock,
  low_stock_threshold,
  allow_pre_order
FROM
  variants
WHERE
  sku = $1
  AND deleted_at IS NULL;

-- name: ListVariantsByProductId :many
SELECT
  id AS variant_id,
  product_id,
  sku,
  name,
  price,
  images,
  attributes,
  created_at,
  updated_at,
  stock,
  reserved_stock,
  low_stock_threshold,
  allow_pre_order
FROM
  variants
WHERE
  product_id = $1
  AND deleted_at IS NULL
ORDER BY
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

-- name: CountVariantsByProductId :one
SELECT
  COUNT(*)
FROM
  variants
WHERE
  product_id = $1
  AND deleted_at IS NULL;

-- name: UpdateVariant :one
UPDATE variants
SET
  sku = COALESCE(sqlc.narg ('sku'), sku),
  name = COALESCE(sqlc.narg ('name'), name),
  price = COALESCE(sqlc.narg ('price'), price),
  images = COALESCE(sqlc.narg ('images'), images),
  attributes = COALESCE(sqlc.narg ('attributes'), attributes),
  low_stock_threshold = COALESCE(
    sqlc.narg ('low_stock_threshold'),
    low_stock_threshold
  ),
  allow_pre_order = COALESCE(sqlc.narg ('allow_pre_order'), allow_pre_order)
WHERE
  id = sqlc.arg ('variant_id')
  AND deleted_at IS NULL
RETURNING
  id AS variant_id,
  product_id,
  sku,
  name,
  price,
  images,
  attributes,
  created_at,
  updated_at,
  stock,
  reserved_stock,
  low_stock_threshold,
  allow_pre_order;

-- name: DeleteVariant :exec
UPDATE variants
SET
  deleted_at = NOW()
WHERE
  id = sqlc.arg ('variant_id')
  AND deleted_at IS NULL;

-- name: DeleteVariantsByProductId :exec
UPDATE variants
SET
  deleted_at = NOW()
WHERE
  product_id = $1
  AND deleted_at IS NULL;

-- name: CheckSkuExistsExcludeId :one
SELECT
  EXISTS (
    SELECT
      1
    FROM
      variants
    WHERE
      sku = $1
      AND id != sqlc.arg ('exclude_variant_id')
      AND deleted_at IS NULL
  );

-- name: GetVariantsByIds :many
SELECT
  id AS variant_id,
  product_id,
  sku,
  name,
  price,
  images,
  attributes,
  created_at,
  updated_at,
  stock,
  reserved_stock,
  low_stock_threshold,
  allow_pre_order
FROM
  variants
WHERE
  id = ANY (sqlc.arg ('variant_ids')::UUID[])
  AND deleted_at IS NULL
ORDER BY
  id;

-- name: CreateVariantsWithBatchOne :batchone
INSERT INTO
  variants (product_id, sku, name, price, images, attributes)
VALUES
  ($1, $2, $3, $4, $5, $6)
RETURNING
  id AS variant_id,
  product_id,
  sku,
  name,
  price,
  images,
  attributes,
  created_at,
  updated_at,
  stock,
  reserved_stock,
  low_stock_threshold,
  allow_pre_order;

-- name: UpsertVariantsByProductIdBatchOne :batchone
INSERT INTO
  variants AS v (product_id, sku, name, price, images, attributes)
VALUES
  ($1, $2, $3, $4, $5, $6)
ON CONFLICT (sku) DO UPDATE
SET
  name = EXCLUDED.name,
  price = EXCLUDED.price,
  images = EXCLUDED.images,
  attributes = EXCLUDED.attributes,
  updated_at = NOW(),
  deleted_at = NULL
WHERE
  (
    v.name IS DISTINCT FROM EXCLUDED.name
    OR v.price IS DISTINCT FROM EXCLUDED.price
    OR v.images IS DISTINCT FROM EXCLUDED.images
    OR v.attributes IS DISTINCT FROM EXCLUDED.attributes
    OR v.deleted_at IS NOT NULL
  )
RETURNING
  id AS variant_id,
  product_id,
  sku,
  name,
  price,
  images,
  attributes,
  created_at,
  updated_at,
  stock,
  reserved_stock,
  low_stock_threshold,
  allow_pre_order;

-- name: SoftDeleteMissingVariants :execrows
UPDATE variants
SET
  deleted_at = NOW()
WHERE
  product_id = sqlc.arg ('product_id')
  AND deleted_at IS NULL
  AND sku <> ALL (sqlc.arg ('keep_skus')::TEXT[]);

-- name: SoftDeleteMissingVariantsByIds :execrows
UPDATE variants
SET
  deleted_at = NOW()
WHERE
  product_id = sqlc.arg ('product_id')
  AND deleted_at IS NULL
  AND id <> ALL (sqlc.arg ('keep_variant_ids')::UUID[]);

-- name: ListVariantsByProductIds :many
SELECT
  id AS variant_id,
  product_id,
  sku,
  name,
  price,
  images,
  attributes,
  created_at,
  updated_at,
  stock,
  reserved_stock,
  low_stock_threshold,
  allow_pre_order
FROM
  variants
WHERE
  product_id = ANY (sqlc.arg ('product_ids')::UUID[])
  AND deleted_at IS NULL
ORDER BY
  created_at DESC;

-- ---- Inventory Stock Queries ----
-- name: ReserveStock :one
UPDATE variants
SET
  reserved_stock = reserved_stock + sqlc.arg ('delta')::BIGINT
WHERE
  id = sqlc.arg ('variant_id')
  AND deleted_at IS NULL
  AND (
    allow_pre_order = TRUE
    OR (stock - reserved_stock) >= sqlc.arg ('delta')::BIGINT
  )
RETURNING
  id AS variant_id,
  stock,
  reserved_stock;

-- name: ReleaseStock :one
UPDATE variants
SET
  reserved_stock = reserved_stock - sqlc.arg ('delta')::BIGINT
WHERE
  id = sqlc.arg ('variant_id')
  AND deleted_at IS NULL
  AND reserved_stock >= sqlc.arg ('delta')::BIGINT
RETURNING
  id AS variant_id,
  stock,
  reserved_stock;

-- name: DeductStock :one
UPDATE variants
SET
  stock = stock - sqlc.arg ('delta')::BIGINT,
  reserved_stock = reserved_stock - sqlc.arg ('delta')::BIGINT
WHERE
  id = sqlc.arg ('variant_id')
  AND deleted_at IS NULL
  AND stock >= sqlc.arg ('delta')::BIGINT
  AND reserved_stock >= sqlc.arg ('delta')::BIGINT
RETURNING
  id AS variant_id,
  stock,
  reserved_stock;

-- name: ReturnStock :one
UPDATE variants
SET
  stock = stock + sqlc.arg ('delta')::BIGINT
WHERE
  id = sqlc.arg ('variant_id')
  AND deleted_at IS NULL
RETURNING
  id AS variant_id,
  stock,
  reserved_stock;

-- name: UpdateVariantStock :one
UPDATE variants
SET
  stock = sqlc.arg ('stock')::BIGINT
WHERE
  id = sqlc.arg ('variant_id')
  AND deleted_at IS NULL
RETURNING
  id AS variant_id,
  stock,
  reserved_stock,
  low_stock_threshold,
  allow_pre_order;

-- name: SetLowStockThreshold :one
UPDATE variants
SET
  low_stock_threshold = sqlc.arg ('threshold')::BIGINT
WHERE
  id = sqlc.arg ('variant_id')
  AND deleted_at IS NULL
RETURNING
  id AS variant_id,
  stock,
  reserved_stock,
  low_stock_threshold,
  allow_pre_order;

-- name: SetAllowPreOrder :one
UPDATE variants
SET
  allow_pre_order = sqlc.arg ('allow')::BOOL
WHERE
  id = sqlc.arg ('variant_id')
  AND deleted_at IS NULL
RETURNING
  id AS variant_id,
  stock,
  reserved_stock,
  low_stock_threshold,
  allow_pre_order;

-- name: GetVariantStockInfo :one
SELECT
  id AS variant_id,
  stock,
  reserved_stock,
  low_stock_threshold,
  allow_pre_order
FROM
  variants
WHERE
  id = sqlc.arg ('variant_id')
  AND deleted_at IS NULL;

-- name: ListLowStockVariants :many
SELECT
  id AS variant_id,
  stock,
  reserved_stock,
  low_stock_threshold,
  allow_pre_order
FROM
  variants
WHERE
  deleted_at IS NULL
  AND (stock - reserved_stock) <= low_stock_threshold
ORDER BY
  (stock - reserved_stock) ASC
LIMIT
  sqlc.arg ('limit')::BIGINT
OFFSET
  sqlc.arg ('offset')::BIGINT;

-- name: CountLowStockVariants :one
SELECT
  COUNT(*)
FROM
  variants
WHERE
  deleted_at IS NULL
  AND (stock - reserved_stock) <= low_stock_threshold;
