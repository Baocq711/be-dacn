-- name: GetWishlistByUserId :many
SELECT
  id AS wishlist_id,
  user_id,
  product_id,
  created_at
FROM
  wishlists
WHERE
  user_id = $1
ORDER BY
  CASE
    WHEN sqlc.narg ('order_by')::text = 'created_at'
    AND sqlc.narg ('order')::text = 'asc' THEN created_at
  END ASC,
  created_at DESC
LIMIT
  sqlc.arg ('limit')::bigint
OFFSET
  sqlc.arg ('offset')::bigint;

-- name: CountWishlistByUserId :one
SELECT
  COUNT(*)
FROM
  wishlists
WHERE
  user_id = $1;

-- name: AddToWishlist :many
INSERT INTO
  wishlists (user_id, product_id)
SELECT
  $1,
  UNNEST(sqlc.arg (product_ids)::UUID[])
ON CONFLICT (user_id, product_id) DO NOTHING
RETURNING
  id AS wishlist_id,
  user_id,
  product_id,
  created_at;

-- name: RemoveFromWishlist :execrows
DELETE FROM wishlists
WHERE
  user_id = $1
  AND product_id = ANY (sqlc.arg (product_ids)::UUID[]);
