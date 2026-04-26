-- name: GetUserLoyaltyPoints :one
SELECT
  loyalty_points
FROM
  users
WHERE
  id = sqlc.arg (user_id)
  AND deleted_at IS NULL;

-- name: UpdateUserLoyaltyPoints :one
UPDATE users
SET
  loyalty_points = loyalty_points + sqlc.arg (points)
WHERE
  id = sqlc.arg (user_id)
  AND deleted_at IS NULL
  AND loyalty_points + sqlc.arg (points) >= 0
RETURNING
  loyalty_points;

-- name: CreatePointTransaction :one
INSERT INTO
  point_transactions (
    user_id,
    type,
    points,
    balance_after,
    reference_type,
    reference_id,
    description
  )
VALUES
  ($1, $2, $3, $4, $5, $6, $7)
RETURNING
  id AS point_transaction_id,
  user_id,
  type,
  points,
  balance_after,
  reference_type,
  reference_id,
  description,
  created_at;

-- name: ListPointTransactions :many
SELECT
  id AS point_transaction_id,
  user_id,
  type,
  points,
  balance_after,
  reference_type,
  reference_id,
  description,
  created_at
FROM
  point_transactions
WHERE
  user_id = sqlc.arg (user_id)
ORDER BY
  created_at DESC
LIMIT
  $1
OFFSET
  $2;

-- name: CountPointTransactions :one
SELECT
  COUNT(*)
FROM
  point_transactions
WHERE
  user_id = sqlc.arg (user_id);

-- name: GetPointTransactionByReference :one
SELECT
  id AS point_transaction_id,
  user_id,
  type,
  points,
  balance_after,
  reference_type,
  reference_id,
  description,
  created_at
FROM
  point_transactions
WHERE
  reference_type = $1
  AND reference_id = $2
  AND type = $3
LIMIT
  1;
