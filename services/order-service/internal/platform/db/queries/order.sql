
-- name: CreateOrder :one
INSERT INTO
  orders (
    user_id,
    order_type,
    total_products_price,
    shipment_fee,
    voucher_discount,
    point_discount,
    final_amount,
    shipment_address,
    payment_method,
    note,
    reason
  )
VALUES
  (
    sqlc.arg ('user_id'),
    sqlc.arg ('order_type'),
    sqlc.arg ('total_products_price'),
    sqlc.arg ('shipment_fee'),
    sqlc.arg ('voucher_discount'),
    sqlc.arg ('point_discount'),
    sqlc.arg ('final_amount'),
    sqlc.arg ('shipment_address'),
    sqlc.arg ('payment_method'),
    sqlc.narg ('note'),
    sqlc.narg ('reason')
  )
RETURNING
  id AS order_id,
  user_id,
  status,
  order_type,
  total_products_price,
  shipment_fee,
  voucher_discount,
  point_discount,
  final_amount,
  shipment_address,
  payment_method,
  note,
  reason,
  created_at,
  updated_at,
  deleted_at;

-- name: CreateOrderItem :one
INSERT INTO
  order_items (
    order_id,
    product_id,
    variant_id,
    product_name,
    sku,
    images,
    original_price,
    applied_discount,
    final_price,
    quantity,
    item_type,
    linked_item_id
  )
VALUES
  (
    sqlc.arg ('order_id'),
    sqlc.arg ('product_id'),
    sqlc.arg ('variant_id'),
    sqlc.arg ('product_name'),
    sqlc.arg ('sku'),
    sqlc.arg ('images'),
    sqlc.arg ('original_price'),
    sqlc.arg ('applied_discount'),
    sqlc.arg ('final_price'),
    sqlc.arg ('quantity'),
    sqlc.arg ('item_type'),
    sqlc.narg ('linked_item_id')
  )
RETURNING
  id AS order_item_id,
  order_id,
  product_id,
  variant_id,
  product_name,
  sku,
  images,
  original_price,
  applied_discount,
  final_price,
  quantity,
  item_type,
  linked_item_id,
  created_at;

-- name: CreateOrderRelation :one
INSERT INTO
  order_relations (source_order_id, target_order_id, type)
VALUES
  (
    sqlc.arg ('source_order_id'),
    sqlc.arg ('target_order_id'),
    sqlc.arg ('type')
  )
RETURNING
  id AS relation_id,
  source_order_id,
  target_order_id,
  type,
  created_at;

-- name: GetOrderById :one
SELECT
  id AS order_id,
  user_id,
  status,
  order_type,
  total_products_price,
  shipment_fee,
  voucher_discount,
  point_discount,
  final_amount,
  shipment_address,
  payment_method,
  note,
  reason,
  created_at,
  updated_at,
  deleted_at
FROM
  orders
WHERE
  id = sqlc.arg ('order_id')
  AND (
    sqlc.arg ('include_deleted')::BOOLEAN
    OR deleted_at IS NULL
  );

-- name: GetOrderByIdAndUserId :one
SELECT
  id AS order_id,
  user_id,
  status,
  order_type,
  total_products_price,
  shipment_fee,
  voucher_discount,
  point_discount,
  final_amount,
  shipment_address,
  payment_method,
  note,
  reason,
  created_at,
  updated_at,
  deleted_at
FROM
  orders
WHERE
  id = sqlc.arg ('order_id')
  AND user_id = sqlc.arg ('user_id')
  AND (
    sqlc.arg ('include_deleted')::BOOLEAN
    OR deleted_at IS NULL
  );

-- name: GetOrderItemsByOrderId :many
SELECT
  id AS order_item_id,
  order_id,
  product_id,
  variant_id,
  product_name,
  sku,
  images,
  original_price,
  applied_discount,
  final_price,
  quantity,
  item_type,
  linked_item_id,
  created_at
FROM
  order_items
WHERE
  order_id = sqlc.arg ('order_id')
ORDER BY
  created_at ASC;

-- name: GetOrderRelationsByOrderId :many
SELECT
  id AS relation_id,
  source_order_id,
  target_order_id,
  type,
  created_at
FROM
  order_relations
WHERE
  source_order_id = sqlc.arg ('order_id')
  OR target_order_id = sqlc.arg ('order_id')
ORDER BY
  CASE
    WHEN sqlc.arg ('order_by')::TEXT = 'created_at'
    AND sqlc.arg ('order')::TEXT = 'ASC' THEN created_at
  END ASC,
  CASE
    WHEN sqlc.arg ('order_by')::TEXT = 'created_at'
    AND sqlc.arg ('order')::TEXT = 'DESC' THEN created_at
  END DESC,
  created_at DESC
LIMIT
  sqlc.arg ('limit')::BIGINT
OFFSET
  sqlc.arg ('offset')::BIGINT;

-- name: CountOrderRelationsByOrderId :one
SELECT
  COUNT(*)::BIGINT
FROM
  order_relations
WHERE
  source_order_id = sqlc.arg ('order_id')
  OR target_order_id = sqlc.arg ('order_id');

-- name: ListMyOrders :many
SELECT
  o.id AS order_id,
  o.user_id,
  o.status,
  o.order_type,
  o.total_products_price,
  o.shipment_fee,
  o.voucher_discount,
  o.point_discount,
  o.final_amount,
  o.shipment_address,
  o.payment_method,
  o.note,
  o.reason,
  o.created_at,
  o.updated_at,
  o.deleted_at
FROM
  orders o
  LEFT JOIN payments p ON p.order_id = o.id
  LEFT JOIN shipments s ON s.order_id = o.id
WHERE
  o.user_id = sqlc.arg ('user_id')
  AND o.deleted_at IS NULL
  AND (
    sqlc.narg ('status')::order_status IS NULL
    OR o.status = sqlc.narg ('status')
  )
  AND (
    sqlc.narg ('order_type')::order_type IS NULL
    OR o.order_type = sqlc.narg ('order_type')
  )
  AND (
    sqlc.narg ('payment_method')::payment_method IS NULL
    OR o.payment_method = sqlc.narg ('payment_method')
  )
  AND (
    sqlc.narg ('payment_status')::payment_status IS NULL
    OR p.status = sqlc.narg ('payment_status')
  )
  AND (
    sqlc.narg ('shipment_status')::shipment_status IS NULL
    OR s.status = sqlc.narg ('shipment_status')
  )
ORDER BY
  CASE
    WHEN sqlc.arg ('order_by')::TEXT = 'created_at'
    AND sqlc.arg ('order')::TEXT = 'ASC' THEN o.created_at
  END ASC,
  CASE
    WHEN sqlc.arg ('order_by')::TEXT = 'created_at'
    AND sqlc.arg ('order')::TEXT = 'DESC' THEN o.created_at
  END DESC,
  CASE
    WHEN sqlc.arg ('order_by')::TEXT = 'updated_at'
    AND sqlc.arg ('order')::TEXT = 'ASC' THEN o.updated_at
  END ASC,
  CASE
    WHEN sqlc.arg ('order_by')::TEXT = 'updated_at'
    AND sqlc.arg ('order')::TEXT = 'DESC' THEN o.updated_at
  END DESC,
  o.created_at DESC
LIMIT
  sqlc.arg ('limit')::BIGINT
OFFSET
  sqlc.arg ('offset')::BIGINT;

-- name: CountMyOrders :one
SELECT
  COUNT(DISTINCT o.id)::BIGINT
FROM
  orders o
  LEFT JOIN payments p ON p.order_id = o.id
  LEFT JOIN shipments s ON s.order_id = o.id
WHERE
  o.user_id = sqlc.arg ('user_id')
  AND o.deleted_at IS NULL
  AND (
    sqlc.narg ('status')::order_status IS NULL
    OR o.status = sqlc.narg ('status')
  )
  AND (
    sqlc.narg ('order_type')::order_type IS NULL
    OR o.order_type = sqlc.narg ('order_type')
  )
  AND (
    sqlc.narg ('payment_method')::payment_method IS NULL
    OR o.payment_method = sqlc.narg ('payment_method')
  )
  AND (
    sqlc.narg ('payment_status')::payment_status IS NULL
    OR p.status = sqlc.narg ('payment_status')
  )
  AND (
    sqlc.narg ('shipment_status')::shipment_status IS NULL
    OR s.status = sqlc.narg ('shipment_status')
  );

-- name: ListOrders :many
SELECT
  o.id AS order_id,
  o.user_id,
  o.status,
  o.order_type,
  o.total_products_price,
  o.shipment_fee,
  o.voucher_discount,
  o.point_discount,
  o.final_amount,
  o.shipment_address,
  o.payment_method,
  o.note,
  o.reason,
  o.created_at,
  o.updated_at,
  o.deleted_at
FROM
  orders o
  LEFT JOIN payments p ON p.order_id = o.id
  LEFT JOIN shipments s ON s.order_id = o.id
WHERE
  (
    sqlc.arg ('include_deleted')::BOOLEAN
    OR o.deleted_at IS NULL
  )
  AND (
    sqlc.narg ('user_id')::UUID IS NULL
    OR o.user_id = sqlc.narg ('user_id')
  )
  AND (
    sqlc.narg ('status')::order_status IS NULL
    OR o.status = sqlc.narg ('status')
  )
  AND (
    sqlc.narg ('order_type')::order_type IS NULL
    OR o.order_type = sqlc.narg ('order_type')
  )
  AND (
    sqlc.narg ('payment_method')::payment_method IS NULL
    OR o.payment_method = sqlc.narg ('payment_method')
  )
  AND (
    sqlc.narg ('payment_status')::payment_status IS NULL
    OR p.status = sqlc.narg ('payment_status')
  )
  AND (
    sqlc.narg ('shipment_status')::shipment_status IS NULL
    OR s.status = sqlc.narg ('shipment_status')
  )
ORDER BY
  CASE
    WHEN sqlc.arg ('order_by')::TEXT = 'created_at'
    AND sqlc.arg ('order')::TEXT = 'ASC' THEN o.created_at
  END ASC,
  CASE
    WHEN sqlc.arg ('order_by')::TEXT = 'created_at'
    AND sqlc.arg ('order')::TEXT = 'DESC' THEN o.created_at
  END DESC,
  CASE
    WHEN sqlc.arg ('order_by')::TEXT = 'updated_at'
    AND sqlc.arg ('order')::TEXT = 'ASC' THEN o.updated_at
  END ASC,
  CASE
    WHEN sqlc.arg ('order_by')::TEXT = 'updated_at'
    AND sqlc.arg ('order')::TEXT = 'DESC' THEN o.updated_at
  END DESC,
  o.created_at DESC
LIMIT
  sqlc.arg ('limit')::BIGINT
OFFSET
  sqlc.arg ('offset')::BIGINT;

-- name: CountOrders :one
SELECT
  COUNT(DISTINCT o.id)::BIGINT
FROM
  orders o
  LEFT JOIN payments p ON p.order_id = o.id
  LEFT JOIN shipments s ON s.order_id = o.id
WHERE
  (
    sqlc.arg ('include_deleted')::BOOLEAN
    OR o.deleted_at IS NULL
  )
  AND (
    sqlc.narg ('user_id')::UUID IS NULL
    OR o.user_id = sqlc.narg ('user_id')
  )
  AND (
    sqlc.narg ('status')::order_status IS NULL
    OR o.status = sqlc.narg ('status')
  )
  AND (
    sqlc.narg ('order_type')::order_type IS NULL
    OR o.order_type = sqlc.narg ('order_type')
  )
  AND (
    sqlc.narg ('payment_method')::payment_method IS NULL
    OR o.payment_method = sqlc.narg ('payment_method')
  )
  AND (
    sqlc.narg ('payment_status')::payment_status IS NULL
    OR p.status = sqlc.narg ('payment_status')
  )
  AND (
    sqlc.narg ('shipment_status')::shipment_status IS NULL
    OR s.status = sqlc.narg ('shipment_status')
  );

-- name: UpdateOrderStatusById :one
-- Optimistic concurrency: only updates the row if its current status matches
-- the expected from_status. Returns 0 rows if another transaction already
-- moved the order to a different status, preventing double side-effects
-- (e.g., double DeductStock when two CONFIRM requests race).
UPDATE orders
SET
  status = sqlc.arg ('status'),
  reason = COALESCE(sqlc.narg ('reason')::TEXT, reason)
WHERE
  id = sqlc.arg ('order_id')
  AND status = sqlc.arg ('from_status')
  AND deleted_at IS NULL
RETURNING
  id AS order_id,
  user_id,
  status,
  order_type,
  total_products_price,
  shipment_fee,
  voucher_discount,
  point_discount,
  final_amount,
  shipment_address,
  payment_method,
  note,
  reason,
  created_at,
  updated_at,
  deleted_at;

-- name: SoftDeleteOrderById :one
UPDATE orders
SET
  deleted_at = COALESCE(deleted_at, NOW())
WHERE
  id = sqlc.arg ('order_id')
RETURNING
  id AS order_id,
  user_id,
  status,
  order_type,
  total_products_price,
  shipment_fee,
  voucher_discount,
  point_discount,
  final_amount,
  shipment_address,
  payment_method,
  note,
  reason,
  created_at,
  updated_at,
  deleted_at;

-- name: RestoreOrderById :one
UPDATE orders
SET
  deleted_at = NULL
WHERE
  id = sqlc.arg ('order_id')
RETURNING
  id AS order_id,
  user_id,
  status,
  order_type,
  total_products_price,
  shipment_fee,
  voucher_discount,
  point_discount,
  final_amount,
  shipment_address,
  payment_method,
  note,
  reason,
  created_at,
  updated_at,
  deleted_at;

-- name: GetOrderByIdempotencyKey :one
SELECT
  id AS order_id,
  user_id,
  status,
  order_type,
  total_products_price,
  shipment_fee,
  voucher_discount,
  point_discount,
  final_amount,
  shipment_address,
  payment_method,
  note,
  reason,
  created_at,
  updated_at,
  deleted_at
FROM
  orders
WHERE
  user_id = sqlc.arg('user_id')
  AND idempotency_key = sqlc.arg('idempotency_key')
  AND deleted_at IS NULL;

-- name: SetOrderIdempotencyAndExpiry :exec
UPDATE orders
SET
  idempotency_key = sqlc.arg('idempotency_key'),
  expires_at = sqlc.narg('expires_at')::TIMESTAMPTZ
WHERE
  id = sqlc.arg('order_id')
  AND deleted_at IS NULL;

-- name: CreateOrderStatusHistory :exec
INSERT INTO
  order_status_histories (
    order_id,
    from_status,
    to_status,
    reason,
    actor_id,
    request_id
  )
VALUES
  (
    sqlc.arg('order_id'),
    sqlc.narg('from_status')::order_status,
    sqlc.arg('to_status'),
    sqlc.narg('reason')::TEXT,
    sqlc.narg('actor_id')::UUID,
    sqlc.narg('request_id')::UUID
  );

-- name: ExpirePendingOrdersBefore :many
UPDATE orders
SET
  status = 'CANCELLED',
  reason = COALESCE(sqlc.narg('reason')::TEXT, reason)
WHERE
  status = 'PENDING'
  AND expires_at IS NOT NULL
  AND expires_at <= sqlc.arg('expired_before')::TIMESTAMPTZ
  AND deleted_at IS NULL
RETURNING
  id AS order_id,
  user_id,
  status,
  order_type,
  total_products_price,
  shipment_fee,
  voucher_discount,
  point_discount,
  final_amount,
  shipment_address,
  payment_method,
  note,
  reason,
  created_at,
  updated_at,
  deleted_at;

-- name: ListOrdersStuckPendingWithPaidPayment :many
-- Reconciliation worker scans for orders whose payment has been recorded
-- as PAID but the order itself never advanced past PENDING (e.g., the IPN
-- tx aborted between updating the payment row and updating the order).
-- Window is bounded so the scan is cheap; older rows go to manual review.
SELECT
  o.id AS order_id,
  o.user_id,
  o.status AS order_status
FROM
  orders o
  JOIN payments p ON p.order_id = o.id
    AND p.deleted_at IS NULL
WHERE
  o.status = 'PENDING'
  AND p.status = 'PAID'
  AND o.created_at > NOW() - INTERVAL '24 hours'
  AND o.deleted_at IS NULL
LIMIT
  sqlc.arg('limit')::BIGINT;
