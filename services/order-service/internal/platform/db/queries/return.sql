-- name: CreateReturnRequest :one
INSERT INTO
  return_requests (
    id,
    order_id,
    user_id,
    reason_code,
    reason_text,
    photos,
    refund_method,
    refund_amount
  )
VALUES
  (
    COALESCE(sqlc.narg ('return_request_id')::uuid, UUIDV7()),
    sqlc.arg ('order_id')::uuid,
    sqlc.arg ('user_id')::uuid,
    sqlc.arg ('reason_code')::return_reason_code,
    sqlc.narg ('reason_text'),
    sqlc.arg ('photos')::TEXT[],
    sqlc.arg ('refund_method')::refund_method,
    sqlc.arg ('refund_amount')::bigint
  )
RETURNING
  id AS return_request_id,
  order_id,
  user_id,
  status,
  reason_code,
  reason_text,
  photos,
  admin_note,
  refund_method,
  refund_amount,
  created_at,
  updated_at;

-- name: CreateReturnRequestItem :one
INSERT INTO
  return_request_items (
    id,
    return_request_id,
    order_item_id,
    quantity,
    item_condition
  )
VALUES
  (
    COALESCE(sqlc.narg ('return_request_item_id')::uuid, UUIDV7()),
    sqlc.arg ('return_request_id')::uuid,
    sqlc.arg ('order_item_id')::uuid,
    sqlc.arg ('quantity')::bigint,
    sqlc.arg ('item_condition')::return_item_condition
  )
RETURNING
  id AS return_request_item_id,
  return_request_id,
  order_item_id,
  quantity,
  item_condition,
  created_at;

-- name: GetReturnRequestById :one
SELECT
  id AS return_request_id,
  order_id,
  user_id,
  status,
  reason_code,
  reason_text,
  photos,
  admin_note,
  refund_method,
  refund_amount,
  created_at,
  updated_at
FROM
  return_requests
WHERE
  id = sqlc.arg ('return_request_id')::uuid;

-- name: ListReturnRequestItems :many
SELECT
  ri.id AS return_request_item_id,
  ri.return_request_id,
  ri.order_item_id,
  ri.quantity,
  ri.item_condition,
  ri.created_at,
  oi.product_id,
  oi.variant_id,
  oi.product_name,
  oi.sku,
  oi.images AS item_images,
  oi.final_price,
  oi.quantity AS purchased_quantity
FROM
  return_request_items ri
  JOIN order_items oi ON oi.id = ri.order_item_id
WHERE
  ri.return_request_id = sqlc.arg ('return_request_id')::uuid
ORDER BY
  ri.created_at ASC;

-- name: ListReturnRequestsByUser :many
SELECT
  id AS return_request_id,
  order_id,
  user_id,
  status,
  reason_code,
  reason_text,
  photos,
  admin_note,
  refund_method,
  refund_amount,
  created_at,
  updated_at
FROM
  return_requests
WHERE
  user_id = sqlc.arg ('user_id')::uuid
  AND (
    sqlc.narg ('status')::return_status IS NULL
    OR status = sqlc.narg ('status')::return_status
  )
ORDER BY
  created_at DESC
LIMIT
  sqlc.arg ('limit')::BIGINT
OFFSET
  sqlc.arg ('offset')::BIGINT;

-- name: CountReturnRequestsByUser :one
SELECT
  COUNT(*)
FROM
  return_requests
WHERE
  user_id = sqlc.arg ('user_id')::uuid
  AND (
    sqlc.narg ('status')::return_status IS NULL
    OR status = sqlc.narg ('status')::return_status
  );

-- name: ListReturnRequestsForAdmin :many
SELECT
  id AS return_request_id,
  order_id,
  user_id,
  status,
  reason_code,
  reason_text,
  photos,
  admin_note,
  refund_method,
  refund_amount,
  created_at,
  updated_at
FROM
  return_requests
WHERE
  (
    sqlc.narg ('status')::return_status IS NULL
    OR status = sqlc.narg ('status')::return_status
  )
ORDER BY
  created_at DESC
LIMIT
  sqlc.arg ('limit')::BIGINT
OFFSET
  sqlc.arg ('offset')::BIGINT;

-- name: CountReturnRequestsForAdmin :one
SELECT
  COUNT(*)
FROM
  return_requests
WHERE
  (
    sqlc.narg ('status')::return_status IS NULL
    OR status = sqlc.narg ('status')::return_status
  );

-- name: UpdateReturnRequestStatus :one
UPDATE return_requests
SET
  status = sqlc.arg ('status')::return_status,
  admin_note = COALESCE(sqlc.narg ('admin_note'), admin_note)
WHERE
  id = sqlc.arg ('return_request_id')::uuid
RETURNING
  id AS return_request_id,
  order_id,
  user_id,
  status,
  reason_code,
  reason_text,
  photos,
  admin_note,
  refund_method,
  refund_amount,
  created_at,
  updated_at;

-- name: CheckReturnExistsForOrder :one
SELECT
  EXISTS (
    SELECT
      1
    FROM
      return_requests
    WHERE
      order_id = sqlc.arg ('order_id')::uuid
      AND status NOT IN ('rejected', 'cancelled', 'refunded')
  );

-- name: SumReturnedQuantityByOrderItem :one
SELECT
  COALESCE(SUM(ri.quantity), 0)::bigint AS returned_qty
FROM
  return_request_items ri
  JOIN return_requests rr ON rr.id = ri.return_request_id
WHERE
  ri.order_item_id = sqlc.arg ('order_item_id')::uuid
  AND rr.status NOT IN ('rejected', 'cancelled');
