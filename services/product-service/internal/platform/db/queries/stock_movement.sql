-- name: InsertStockMovement :one
INSERT INTO
  stock_movements (
    variant_id,
    type,
    delta,
    stock_before,
    stock_after,
    reserved_stock_before,
    reserved_stock_after,
    order_id,
    note
  )
VALUES
  ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING
  id AS movement_id,
  variant_id,
  type,
  delta,
  stock_before,
  stock_after,
  reserved_stock_before,
  reserved_stock_after,
  order_id,
  note,
  created_at;

-- name: ListStockMovementsByVariantId :many
SELECT
  id AS movement_id,
  variant_id,
  type,
  delta,
  stock_before,
  stock_after,
  reserved_stock_before,
  reserved_stock_after,
  order_id,
  note,
  created_at
FROM
  stock_movements
WHERE
  variant_id = sqlc.arg ('variant_id')
ORDER BY
  created_at DESC
LIMIT
  sqlc.arg ('limit')::BIGINT
OFFSET
  sqlc.arg ('offset')::BIGINT;

-- name: CountStockMovementsByVariantId :one
SELECT
  COUNT(*)
FROM
  stock_movements
WHERE
  variant_id = sqlc.arg ('variant_id');
