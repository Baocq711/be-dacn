-- name: CreateReview :one
INSERT INTO
  reviews (
    product_id,
    user_id,
    order_id,
    rating,
    comment,
    images
  )
VALUES
  ($1, $2, $3, sqlc.arg ('rating')::BIGINT, $4, $5)
RETURNING
  id AS review_id,
  product_id,
  user_id,
  order_id,
  rating::BIGINT AS rating,
  comment,
  images,
  is_approved,
  created_at,
  updated_at;

-- name: GetReviewById :one
SELECT
  id AS review_id,
  product_id,
  user_id,
  order_id,
  rating::BIGINT AS rating,
  comment,
  images,
  is_approved,
  created_at,
  updated_at
FROM
  reviews
WHERE
  id = sqlc.arg ('review_id')
  AND deleted_at IS NULL;

-- name: ListApprovedReviewsByProductId :many
SELECT
  id AS review_id,
  product_id,
  user_id,
  order_id,
  rating::BIGINT AS rating,
  comment,
  images,
  is_approved,
  created_at,
  updated_at
FROM
  reviews
WHERE
  product_id = $1
  AND is_approved = TRUE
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

-- name: CountApprovedReviewsByProductId :one
SELECT
  COUNT(*)
FROM
  reviews
WHERE
  product_id = $1
  AND is_approved = TRUE
  AND deleted_at IS NULL;

-- name: GetProductRatingStats :one
SELECT
  COALESCE(AVG(rating), 0)::FLOAT AS average_rating,
  COUNT(*) AS total_reviews
FROM
  reviews
WHERE
  product_id = $1
  AND is_approved = TRUE
  AND deleted_at IS NULL;

-- name: ApproveReview :one
UPDATE reviews
SET
  is_approved = TRUE
WHERE
  id = sqlc.arg ('review_id')
  AND deleted_at IS NULL
RETURNING
  id AS review_id,
  product_id,
  user_id,
  order_id,
  rating::BIGINT AS rating,
  comment,
  images,
  is_approved,
  created_at,
  updated_at;

-- name: ModerateReview :one
UPDATE reviews
SET
  is_approved = sqlc.arg ('approved')::BOOLEAN
WHERE
  id = sqlc.arg ('review_id')
  AND deleted_at IS NULL
RETURNING
  id AS review_id,
  product_id,
  user_id,
  order_id,
  rating::BIGINT AS rating,
  comment,
  images,
  is_approved,
  created_at,
  updated_at;

-- name: ListReviews :many
SELECT
  id AS review_id,
  product_id,
  user_id,
  order_id,
  rating::BIGINT AS rating,
  comment,
  images,
  is_approved,
  created_at,
  updated_at
FROM
  reviews
WHERE
  (
    sqlc.narg ('product_id')::uuid IS NULL
    OR product_id = sqlc.narg ('product_id')::uuid
  )
  AND (
    sqlc.narg ('user_id')::uuid IS NULL
    OR user_id = sqlc.narg ('user_id')::uuid
  )
  AND (
    sqlc.narg ('is_approved')::BOOLEAN IS NULL
    OR is_approved = sqlc.narg ('is_approved')::BOOLEAN
  )
  AND (
    sqlc.narg ('rating')::BIGINT IS NULL
    OR rating = sqlc.narg ('rating')::BIGINT
  )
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

-- name: CountReviews :one
SELECT
  COUNT(*)
FROM
  reviews
WHERE
  (
    sqlc.narg ('product_id')::uuid IS NULL
    OR product_id = sqlc.narg ('product_id')::uuid
  )
  AND (
    sqlc.narg ('user_id')::uuid IS NULL
    OR user_id = sqlc.narg ('user_id')::uuid
  )
  AND (
    sqlc.narg ('is_approved')::BOOLEAN IS NULL
    OR is_approved = sqlc.narg ('is_approved')::BOOLEAN
  )
  AND (
    sqlc.narg ('rating')::BIGINT IS NULL
    OR rating = sqlc.narg ('rating')::BIGINT
  )
  AND deleted_at IS NULL;

-- name: DeleteReview :exec
UPDATE reviews
SET
  deleted_at = NOW()
WHERE
  id = sqlc.arg ('review_id')
  AND deleted_at IS NULL;

-- name: CheckUserReviewedOrder :one
SELECT
  EXISTS (
    SELECT
      1
    FROM
      reviews
    WHERE
      user_id = $1
      AND order_id = $2
      AND product_id = $3
      AND deleted_at IS NULL
  );
