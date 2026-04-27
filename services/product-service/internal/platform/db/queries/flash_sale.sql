-- name: CreateFlashSale :one
INSERT INTO
  flash_sales (
    name,
    description,
    start_time,
    end_time,
    status,
    is_active
  )
VALUES
  ($1, $2, $3, $4, $5, TRUE)
RETURNING
  id AS flash_sale_id,
  name,
  description,
  start_time,
  end_time,
  status,
  is_active,
  created_at,
  updated_at;

-- name: GetFlashSaleById :one
SELECT
  fs.id AS flash_sale_id,
  fs.name,
  fs.description,
  fs.start_time,
  fs.end_time,
  fs.status,
  fs.is_active,
  fs.created_at,
  fs.updated_at
FROM
  flash_sales fs
WHERE
  fs.id = sqlc.arg ('flash_sale_id')
  AND fs.deleted_at IS NULL;

-- name: ListFlashSales :many
SELECT
  fs.id AS flash_sale_id,
  fs.name,
  fs.description,
  fs.start_time,
  fs.end_time,
  fs.status,
  fs.is_active,
  fs.created_at,
  fs.updated_at
FROM
  flash_sales fs
WHERE
  (
    sqlc.narg ('status')::flash_sale_status IS NULL
    OR fs.status = sqlc.narg ('status')::flash_sale_status
  )
  AND fs.deleted_at IS NULL
ORDER BY
  fs.created_at DESC
LIMIT
  sqlc.arg ('limit')::BIGINT
OFFSET
  sqlc.arg ('offset')::BIGINT;

-- name: CountFlashSales :one
SELECT
  COUNT(*)
FROM
  flash_sales fs
WHERE
  (
    sqlc.narg ('status')::flash_sale_status IS NULL
    OR fs.status = sqlc.narg ('status')::flash_sale_status
  )
  AND fs.deleted_at IS NULL;

-- name: UpdateFlashSale :one
UPDATE flash_sales
SET
  name = COALESCE(sqlc.narg ('name'), name),
  description = COALESCE(sqlc.narg ('description'), description),
  start_time = COALESCE(sqlc.narg ('start_time'), start_time),
  end_time = COALESCE(sqlc.narg ('end_time'), end_time),
  is_active = COALESCE(sqlc.narg ('is_active'), is_active)
WHERE
  id = sqlc.arg ('flash_sale_id')
  AND deleted_at IS NULL
RETURNING
  id AS flash_sale_id,
  name,
  description,
  start_time,
  end_time,
  status,
  is_active,
  created_at,
  updated_at;

-- name: DeleteFlashSale :exec
UPDATE flash_sales
SET
  deleted_at = NOW()
WHERE
  id = sqlc.arg ('flash_sale_id')
  AND deleted_at IS NULL;

-- name: GetActiveFlashSales :many
SELECT
  fs.id AS flash_sale_id,
  fs.name,
  fs.description,
  fs.start_time,
  fs.end_time,
  fs.status,
  fs.is_active,
  fs.created_at,
  fs.updated_at
FROM
  flash_sales fs
WHERE
  fs.status = 'active'
  AND fs.is_active = TRUE
  AND fs.deleted_at IS NULL
  AND fs.start_time <= NOW()
  AND fs.end_time > NOW();

-- name: AddFlashSaleItem :one
INSERT INTO
  flash_sale_items (
    flash_sale_id,
    variant_id,
    flash_price,
    original_price,
    stock_limit
  )
VALUES
  (
    $1,
    $2,
    $3,
    (
      SELECT
        price
      FROM
        variants
      WHERE
        id = $2
        AND deleted_at IS NULL
    ),
    $4
  )
RETURNING
  id AS flash_sale_item_id,
  flash_sale_id,
  variant_id,
  flash_price,
  original_price,
  stock_limit,
  sold_count;

-- name: RemoveFlashSaleItems :exec
DELETE FROM flash_sale_items
WHERE
  flash_sale_id = sqlc.arg ('flash_sale_id');

-- name: ListFlashSaleItemsByFlashSaleId :many
SELECT
  fsi.id AS flash_sale_item_id,
  fsi.flash_sale_id,
  fsi.variant_id,
  fsi.flash_price,
  fsi.original_price,
  fsi.stock_limit,
  fsi.sold_count
FROM
  flash_sale_items fsi
WHERE
  fsi.flash_sale_id = sqlc.arg ('flash_sale_id');

-- name: GetFlashSalePricesByVariantIds :many
SELECT
  fsi.variant_id,
  fsi.flash_price,
  fsi.original_price,
  fsi.flash_sale_id
FROM
  flash_sale_items fsi
  INNER JOIN flash_sales fs ON fs.id = fsi.flash_sale_id
WHERE
  fsi.variant_id = ANY (sqlc.arg ('variant_ids')::UUID[])
  AND fs.status = 'active'
  AND fs.is_active = TRUE
  AND fs.deleted_at IS NULL
  AND fs.start_time <= NOW()
  AND fs.end_time > NOW();

-- name: IncrementFlashSaleItemSoldCount :execrows
UPDATE flash_sale_items
SET
  sold_count = sold_count + sqlc.arg ('quantity')::BIGINT
WHERE
  flash_sale_id = sqlc.arg ('flash_sale_id')
  AND variant_id = sqlc.arg ('variant_id')
  AND sold_count + sqlc.arg ('quantity')::BIGINT <= stock_limit;
