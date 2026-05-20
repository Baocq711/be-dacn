-- name: CreateShipment :one
INSERT INTO
  shipments (order_id, status)
VALUES
  (sqlc.arg ('order_id'), sqlc.arg ('status'))
RETURNING
  id AS shipment_id,
  order_id,
  carrier,
  tracking_number,
  status,
  shipped_at,
  delivered_at,
  created_at,
  updated_at,
  deleted_at;

-- name: GetShipmentById :one
SELECT
  id AS shipment_id,
  order_id,
  carrier,
  tracking_number,
  status,
  shipped_at,
  delivered_at,
  created_at,
  updated_at,
  deleted_at
FROM
  shipments
WHERE
  id = sqlc.arg ('shipment_id')
  AND (
    sqlc.arg ('include_deleted')::BOOLEAN
    OR deleted_at IS NULL
  );

-- name: GetShipmentByOrderId :one
SELECT
  id AS shipment_id,
  order_id,
  carrier,
  tracking_number,
  status,
  shipped_at,
  delivered_at,
  created_at,
  updated_at,
  deleted_at
FROM
  shipments
WHERE
  order_id = sqlc.arg ('order_id')
  AND (
    sqlc.arg ('include_deleted')::BOOLEAN
    OR deleted_at IS NULL
  );

-- name: GetShipmentByTrackingNumber :one
SELECT
  id AS shipment_id,
  order_id,
  carrier,
  tracking_number,
  status,
  shipped_at,
  delivered_at,
  created_at,
  updated_at,
  deleted_at
FROM
  shipments
WHERE
  tracking_number = sqlc.arg ('tracking_number')
  AND (
    sqlc.arg ('include_deleted')::BOOLEAN
    OR deleted_at IS NULL
  );

-- name: ListShipments :many
SELECT
  id AS shipment_id,
  order_id,
  carrier,
  tracking_number,
  status,
  shipped_at,
  delivered_at,
  created_at,
  updated_at,
  deleted_at
FROM
  shipments
WHERE
  (
    sqlc.arg ('include_deleted')::BOOLEAN
    OR deleted_at IS NULL
  )
  AND (
    sqlc.narg ('order_id')::UUID IS NULL
    OR order_id = sqlc.narg ('order_id')
  )
  AND (
    sqlc.narg ('status')::shipment_status IS NULL
    OR status = sqlc.narg ('status')
  )
  AND (
    sqlc.narg ('carrier')::TEXT IS NULL
    OR carrier = sqlc.narg ('carrier')
  )
ORDER BY
  CASE
    WHEN sqlc.arg ('order_by')::TEXT = 'created_at'
    AND sqlc.arg ('order')::TEXT = 'ASC' THEN created_at
  END ASC,
  CASE
    WHEN sqlc.arg ('order_by')::TEXT = 'created_at'
    AND sqlc.arg ('order')::TEXT = 'DESC' THEN created_at
  END DESC,
  CASE
    WHEN sqlc.arg ('order_by')::TEXT = 'updated_at'
    AND sqlc.arg ('order')::TEXT = 'ASC' THEN updated_at
  END ASC,
  CASE
    WHEN sqlc.arg ('order_by')::TEXT = 'updated_at'
    AND sqlc.arg ('order')::TEXT = 'DESC' THEN updated_at
  END DESC,
  created_at DESC
LIMIT
  sqlc.arg ('limit')::BIGINT
OFFSET
  sqlc.arg ('offset')::BIGINT;

-- name: CountShipments :one
SELECT
  COUNT(*)::BIGINT
FROM
  shipments
WHERE
  (
    sqlc.arg ('include_deleted')::BOOLEAN
    OR deleted_at IS NULL
  )
  AND (
    sqlc.narg ('order_id')::UUID IS NULL
    OR order_id = sqlc.narg ('order_id')
  )
  AND (
    sqlc.narg ('status')::shipment_status IS NULL
    OR status = sqlc.narg ('status')
  )
  AND (
    sqlc.narg ('carrier')::TEXT IS NULL
    OR carrier = sqlc.narg ('carrier')
  );

-- name: UpdateShipmentStatusById :one
-- Optimistic concurrency: only updates if the current status equals from_status.
UPDATE shipments
SET
  status = sqlc.arg ('status'),
  carrier = COALESCE(sqlc.narg ('carrier')::TEXT, carrier),
  tracking_number = COALESCE(
    sqlc.narg ('tracking_number')::TEXT,
    tracking_number
  ),
  shipped_at = CASE
    WHEN sqlc.arg ('status') IN ('shipped', 'in_transit', 'delivered') THEN COALESCE(shipped_at, NOW())
    ELSE shipped_at
  END,
  delivered_at = CASE
    WHEN sqlc.arg ('status') = 'delivered' THEN COALESCE(delivered_at, NOW())
    ELSE delivered_at
  END
WHERE
  id = sqlc.arg ('shipment_id')
  AND status = sqlc.arg ('from_status')
  AND deleted_at IS NULL
RETURNING
  id AS shipment_id,
  order_id,
  carrier,
  tracking_number,
  status,
  shipped_at,
  delivered_at,
  created_at,
  updated_at,
  deleted_at;

-- name: UpdateTrackingInfoById :one
UPDATE shipments
SET
  carrier = sqlc.arg ('carrier'),
  tracking_number = sqlc.arg ('tracking_number')
WHERE
  id = sqlc.arg ('shipment_id')
  AND deleted_at IS NULL
RETURNING
  id AS shipment_id,
  order_id,
  carrier,
  tracking_number,
  status,
  shipped_at,
  delivered_at,
  created_at,
  updated_at,
  deleted_at;

-- name: SoftDeleteShipmentById :one
UPDATE shipments
SET
  deleted_at = COALESCE(deleted_at, NOW())
WHERE
  id = sqlc.arg ('shipment_id')
RETURNING
  id AS shipment_id,
  order_id,
  carrier,
  tracking_number,
  status,
  shipped_at,
  delivered_at,
  created_at,
  updated_at,
  deleted_at;

-- name: RestoreShipmentById :one
UPDATE shipments
SET
  deleted_at = NULL
WHERE
  id = sqlc.arg ('shipment_id')
RETURNING
  id AS shipment_id,
  order_id,
  carrier,
  tracking_number,
  status,
  shipped_at,
  delivered_at,
  created_at,
  updated_at,
  deleted_at;
