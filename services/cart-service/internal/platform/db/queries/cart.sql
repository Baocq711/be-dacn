-- name: CreateCart :one
INSERT INTO
  carts (user_id, name, status)
VALUES
  (
    $1,
    COALESCE(sqlc.narg ('name')::TEXT, 'Giỏ hàng'),
    COALESCE(sqlc.narg ('status')::cart_status, 'ACTIVE')
  )
RETURNING
  id AS cart_id,
  user_id,
  name,
  status,
  created_at,
  updated_at;

-- name: GetActiveCartByUserId :one
SELECT
  id AS cart_id,
  user_id,
  name,
  status,
  created_at,
  updated_at
FROM
  carts
WHERE
  user_id = $1
  AND status = 'ACTIVE';

-- name: GetCartById :one
SELECT
  id AS cart_id,
  user_id,
  name,
  status,
  created_at,
  updated_at
FROM
  carts
WHERE
  id = sqlc.arg ('cart_id');

-- name: GetCartByIdAndUserId :one
SELECT
  id AS cart_id,
  user_id,
  name,
  status,
  created_at,
  updated_at
FROM
  carts
WHERE
  id = sqlc.arg ('cart_id')
  AND user_id = $1;

-- name: CountCartsByUserId :one
SELECT
  COUNT(*)
FROM
  carts
WHERE
  user_id = $1;

-- name: ListCartsByUserId :many
SELECT
  id AS cart_id,
  user_id,
  name,
  status,
  created_at,
  updated_at
FROM
  carts
WHERE
  user_id = $1
ORDER BY
  CASE
    WHEN sqlc.narg ('order_by')::TEXT = 'created_at'
    AND sqlc.narg ('order')::TEXT = 'asc' THEN created_at
  END ASC,
  CASE
    WHEN sqlc.narg ('order_by')::TEXT = 'updated_at'
    AND sqlc.narg ('order')::TEXT = 'asc' THEN updated_at
  END ASC,
  CASE
    WHEN sqlc.narg ('order_by')::TEXT = 'name'
    AND sqlc.narg ('order')::TEXT = 'asc' THEN name
  END ASC,
  CASE
    WHEN sqlc.narg ('order_by')::TEXT = 'status'
    AND sqlc.narg ('order')::TEXT = 'asc' THEN status::TEXT
  END ASC,
  updated_at DESC
LIMIT
  sqlc.arg ('limit')::BIGINT
OFFSET
  sqlc.arg ('offset')::BIGINT;

-- name: GetCartItemsByCartId :many
SELECT
  id AS cart_item_id,
  cart_id,
  variant_id,
  quantity,
  created_at,
  updated_at
FROM
  cart_items
WHERE
  cart_id = $1
ORDER BY
  created_at ASC;

-- name: UpsertCartItem :one
INSERT INTO
  cart_items (cart_id, variant_id, quantity)
VALUES
  ($1, $2, $3)
ON CONFLICT (cart_id, variant_id) DO UPDATE
SET
  quantity = cart_items.quantity + EXCLUDED.quantity
RETURNING
  id AS cart_item_id,
  cart_id,
  variant_id,
  quantity,
  created_at,
  updated_at;

-- name: GetCartItemByIdAndUserId :one
SELECT
  ci.id AS cart_item_id,
  ci.cart_id,
  ci.variant_id,
  ci.quantity,
  ci.created_at,
  ci.updated_at
FROM
  cart_items ci
  JOIN carts c ON c.id = ci.cart_id
WHERE
  ci.id = sqlc.arg ('cart_item_id')
  AND c.user_id = $1;

-- name: UpdateCartItemQuantityByIdAndUserId :one
UPDATE cart_items ci
SET
  quantity = $1
FROM
  carts c
WHERE
  c.id = ci.cart_id
  AND ci.id = sqlc.arg ('cart_item_id')
  AND c.user_id = $2
  AND c.status = 'ACTIVE'
RETURNING
  ci.id AS cart_item_id,
  ci.cart_id,
  ci.variant_id,
  ci.quantity,
  ci.created_at,
  ci.updated_at;

-- name: RemoveCartItemByIdAndUserId :execrows
DELETE FROM cart_items ci USING carts c
WHERE
  c.id = ci.cart_id
  AND ci.id = sqlc.arg ('cart_item_id')
  AND c.user_id = $1
  AND c.status = 'ACTIVE';

-- name: ClearCartByIdAndUserId :execrows
DELETE FROM cart_items ci USING carts c
WHERE
  c.id = ci.cart_id
  AND ci.cart_id = $1
  AND c.user_id = $2
  AND c.status = 'ACTIVE';

-- name: CheckoutCartByIdAndUserId :execrows
UPDATE carts
SET
  status = 'CHECKED_OUT'
WHERE
  id = sqlc.arg ('cart_id')
  AND user_id = $1
  AND status = 'ACTIVE';
