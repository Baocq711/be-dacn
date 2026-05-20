-- name: CreatePromotion :one
INSERT INTO
  promotions (
    id,
    name,
    description,
    discount_type,
    discount_value,
    target_type,
    coupon_code,
    min_order_amount,
    max_discount_amount,
    usage_limit,
    per_user_limit,
    start_date,
    end_date
  )
VALUES
  (
    sqlc.narg ('promotion_id')::uuid,
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,
    $10,
    $11,
    $12
  )
RETURNING
  id AS promotion_id,
  name,
  description,
  discount_type,
  discount_value,
  target_type,
  coupon_code,
  min_order_amount,
  max_discount_amount,
  usage_limit,
  per_user_limit,
  usage_count,
  start_date,
  end_date,
  is_active,
  created_at,
  updated_at;

-- name: GetPromotionById :one
SELECT
  p.id AS promotion_id,
  p.name,
  p.description,
  p.discount_type,
  p.discount_value,
  p.target_type,
  p.coupon_code,
  p.min_order_amount,
  p.max_discount_amount,
  p.usage_limit,
  p.per_user_limit,
  p.usage_count,
  p.start_date,
  p.end_date,
  p.is_active,
  p.created_at,
  p.updated_at
FROM
  promotions p
WHERE
  p.id = sqlc.arg ('promotion_id')
  AND p.deleted_at IS NULL;

-- name: GetPromotionByCouponCode :one
SELECT
  p.id AS promotion_id,
  p.name,
  p.description,
  p.discount_type,
  p.discount_value,
  p.target_type,
  p.coupon_code,
  p.min_order_amount,
  p.max_discount_amount,
  p.usage_limit,
  p.per_user_limit,
  p.usage_count,
  p.start_date,
  p.end_date,
  p.is_active,
  p.created_at,
  p.updated_at
FROM
  promotions p
WHERE
  p.coupon_code = $1
  AND p.deleted_at IS NULL;

-- name: ListPromotions :many
SELECT
  p.id AS promotion_id,
  p.name,
  p.description,
  p.discount_type,
  p.discount_value,
  p.target_type,
  p.coupon_code,
  p.min_order_amount,
  p.max_discount_amount,
  p.usage_limit,
  p.per_user_limit,
  p.usage_count,
  p.start_date,
  p.end_date,
  p.is_active,
  p.created_at,
  p.updated_at
FROM
  promotions p
WHERE
  (
    sqlc.narg ('search')::text IS NULL
    OR p.name ILIKE '%' || sqlc.narg ('search') || '%'
  )
  AND (
    sqlc.narg ('is_active')::boolean IS NULL
    OR p.is_active = sqlc.narg ('is_active')::boolean
  )
  AND (
    sqlc.narg ('target_type')::promotion_target_type IS NULL
    OR p.target_type = sqlc.narg ('target_type')::promotion_target_type
  )
  AND p.deleted_at IS NULL
ORDER BY
  p.created_at DESC
LIMIT
  sqlc.arg ('limit')::BIGINT
OFFSET
  sqlc.arg ('offset')::BIGINT;

-- name: CountPromotions :one
SELECT
  COUNT(*)
FROM
  promotions p
WHERE
  (
    sqlc.narg ('search')::text IS NULL
    OR p.name ILIKE '%' || sqlc.narg ('search') || '%'
  )
  AND (
    sqlc.narg ('is_active')::boolean IS NULL
    OR p.is_active = sqlc.narg ('is_active')::boolean
  )
  AND (
    sqlc.narg ('target_type')::promotion_target_type IS NULL
    OR p.target_type = sqlc.narg ('target_type')::promotion_target_type
  )
  AND p.deleted_at IS NULL;

-- name: UpdatePromotion :one
UPDATE promotions
SET
  name = COALESCE(sqlc.narg ('name'), name),
  description = COALESCE(sqlc.narg ('description'), description),
  discount_value = COALESCE(sqlc.narg ('discount_value'), discount_value),
  min_order_amount = COALESCE(sqlc.narg ('min_order_amount'), min_order_amount),
  max_discount_amount = COALESCE(
    sqlc.narg ('max_discount_amount'),
    max_discount_amount
  ),
  usage_limit = COALESCE(sqlc.narg ('usage_limit'), usage_limit),
  per_user_limit = COALESCE(sqlc.narg ('per_user_limit'), per_user_limit),
  start_date = COALESCE(sqlc.narg ('start_date'), start_date),
  end_date = COALESCE(sqlc.narg ('end_date'), end_date),
  is_active = COALESCE(sqlc.narg ('is_active'), is_active)
WHERE
  id = sqlc.arg ('promotion_id')
  AND deleted_at IS NULL
RETURNING
  id AS promotion_id,
  name,
  description,
  discount_type,
  discount_value,
  target_type,
  coupon_code,
  min_order_amount,
  max_discount_amount,
  usage_limit,
  per_user_limit,
  usage_count,
  start_date,
  end_date,
  is_active,
  created_at,
  updated_at;

-- name: DeletePromotion :exec
UPDATE promotions
SET
  deleted_at = NOW()
WHERE
  id = sqlc.arg ('promotion_id')
  AND deleted_at IS NULL;

-- name: CheckPromotionExists :one
SELECT
  EXISTS (
    SELECT
      1
    FROM
      promotions
    WHERE
      id = sqlc.arg ('promotion_id')
      AND deleted_at IS NULL
  );

-- name: GetActivePromotions :many
SELECT
  p.id AS promotion_id,
  p.name,
  p.description,
  p.discount_type,
  p.discount_value,
  p.target_type,
  p.coupon_code,
  p.min_order_amount,
  p.max_discount_amount,
  p.usage_limit,
  p.per_user_limit,
  p.usage_count,
  p.start_date,
  p.end_date,
  p.is_active,
  p.created_at,
  p.updated_at
FROM
  promotions p
WHERE
  p.is_active = TRUE
  AND p.deleted_at IS NULL
  AND p.start_date <= NOW()
  AND p.end_date > NOW()
  AND p.coupon_code IS NULL
  AND p.target_type = 'order';

-- name: GetActivePromotionsByProductId :many
SELECT
  p.id AS promotion_id,
  p.name,
  p.description,
  p.discount_type,
  p.discount_value,
  p.target_type,
  p.coupon_code,
  p.min_order_amount,
  p.max_discount_amount,
  p.usage_limit,
  p.per_user_limit,
  p.usage_count,
  p.start_date,
  p.end_date,
  p.is_active,
  p.created_at,
  p.updated_at
FROM
  promotions p
  INNER JOIN promotion_products pp ON pp.promotion_id = p.id
WHERE
  p.is_active = TRUE
  AND p.deleted_at IS NULL
  AND p.start_date <= NOW()
  AND p.end_date > NOW()
  AND p.coupon_code IS NULL
  AND pp.product_id = sqlc.arg ('product_id');

-- name: IncrementPromotionUsageCount :exec
UPDATE promotions
SET
  usage_count = usage_count + 1
WHERE
  id = sqlc.arg ('promotion_id')
  AND deleted_at IS NULL;

-- name: ReservePromotionUsage :one
-- Atomically check usage_limit + per_user_limit, then increment counter
-- and insert the usage row, all in one statement so two concurrent
-- callers can never both squeeze past a usage_limit boundary.
-- FOR UPDATE on the promotion row serializes contention; returns the
-- number of rows actually inserted (0 = limit exceeded, 1 = reserved).
WITH
  locked AS (
    SELECT
      promotions.id,
      promotions.usage_count,
      promotions.usage_limit,
      promotions.per_user_limit
    FROM
      promotions
    WHERE
      promotions.id = sqlc.arg ('promotion_id')
      AND promotions.deleted_at IS NULL
    FOR UPDATE
  ),
  user_usage AS (
    SELECT
      COUNT(*)::BIGINT AS cnt
    FROM
      promotion_usages
    WHERE
      promotion_usages.promotion_id = sqlc.arg ('promotion_id')
      AND promotion_usages.user_id = sqlc.arg ('user_id')
  ),
  limits_ok AS (
    SELECT
      l.id
    FROM
      locked l,
      user_usage u
    WHERE
      (
        l.usage_limit IS NULL
        OR l.usage_count < l.usage_limit
      )
      AND (
        l.per_user_limit IS NULL
        OR u.cnt < l.per_user_limit
      )
  ),
  inc AS (
    UPDATE promotions
    SET
      usage_count = promotions.usage_count + 1
    WHERE
      promotions.id IN (
        SELECT
          id
        FROM
          limits_ok
      )
    RETURNING
      promotions.id
  ),
  ins AS (
    INSERT INTO
      promotion_usages (promotion_id, user_id, order_id, discount_amount)
    SELECT
      sqlc.arg ('promotion_id'),
      sqlc.arg ('user_id'),
      sqlc.arg ('order_id'),
      sqlc.arg ('discount_amount')
    FROM
      inc
    RETURNING
      promotion_usages.id
  )
SELECT
  COUNT(*)::BIGINT AS reserved
FROM
  ins;

-- name: AddPromotionProduct :exec
INSERT INTO
  promotion_products (promotion_id, product_id)
VALUES
  ($1, $2)
ON CONFLICT DO NOTHING;

-- name: RemovePromotionProducts :exec
DELETE FROM promotion_products
WHERE
  promotion_id = sqlc.arg ('promotion_id');

-- name: ListProductIdsByPromotionId :many
SELECT
  product_id
FROM
  promotion_products
WHERE
  promotion_id = sqlc.arg ('promotion_id');

-- name: CheckPromotionAppliesToProduct :one
SELECT
  EXISTS (
    SELECT
      1
    FROM
      promotion_products
    WHERE
      promotion_id = sqlc.arg ('promotion_id')
      AND product_id = sqlc.arg ('product_id')
  );

-- name: CreatePromotionUsage :one
INSERT INTO
  promotion_usages (promotion_id, user_id, order_id, discount_amount)
VALUES
  ($1, $2, $3, $4)
RETURNING
  id AS usage_id,
  promotion_id,
  user_id,
  order_id,
  discount_amount,
  created_at;

-- name: GetPromotionUsageStats :one
SELECT
  COUNT(*)::BIGINT AS total_uses,
  COALESCE(SUM(discount_amount), 0)::BIGINT AS total_discount
FROM
  promotion_usages
WHERE
  promotion_id = sqlc.arg ('promotion_id');

-- name: ListRecentPromotionUsages :many
SELECT
  id AS usage_id,
  promotion_id,
  user_id,
  order_id,
  discount_amount,
  created_at
FROM
  promotion_usages
WHERE
  promotion_id = sqlc.arg ('promotion_id')
ORDER BY
  created_at DESC
LIMIT
  20;

-- name: CountUserPromotionUsages :one
SELECT
  COUNT(*)::BIGINT
FROM
  promotion_usages
WHERE
  promotion_id = sqlc.arg ('promotion_id')
  AND user_id = sqlc.arg ('user_id');

-- name: AddPromotionCategory :exec
INSERT INTO
  promotion_categories (promotion_id, category_id)
VALUES
  ($1, $2)
ON CONFLICT DO NOTHING;

-- name: RemovePromotionCategories :exec
DELETE FROM promotion_categories
WHERE
  promotion_id = sqlc.arg ('promotion_id');

-- name: ListCategoryIdsByPromotionId :many
SELECT
  category_id
FROM
  promotion_categories
WHERE
  promotion_id = sqlc.arg ('promotion_id');

-- name: CheckPromotionAppliesToCategory :one
SELECT
  EXISTS (
    SELECT
      1
    FROM
      promotion_categories pc
      INNER JOIN categories c ON c.id = pc.category_id
      INNER JOIN categories pc2 ON pc2.id = (
        SELECT
          p.category_id
        FROM
          products p
        WHERE
          p.id = sqlc.arg ('product_id')
      )
    WHERE
      pc.promotion_id = sqlc.arg ('promotion_id')
      AND (pc2.path <@ c.path)
  );
