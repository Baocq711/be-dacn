-- name: CreatePayment :one
INSERT INTO
  payments (order_id, method, status, amount)
VALUES
  (
    sqlc.arg ('order_id'),
    sqlc.arg ('method'),
    sqlc.arg ('status'),
    sqlc.arg ('amount')
  )
RETURNING
  id AS payment_id,
  order_id,
  method AS payment_method,
  status,
  amount,
  paid_at,
  transaction_no,
  bank_code,
  card_type,
  txn_ref,
  vnpay_response_code,
  created_at,
  updated_at,
  deleted_at;

-- name: GetPaymentById :one
SELECT
  id AS payment_id,
  order_id,
  method AS payment_method,
  status,
  amount,
  paid_at,
  transaction_no,
  bank_code,
  card_type,
  txn_ref,
  vnpay_response_code,
  created_at,
  updated_at,
  deleted_at
FROM
  payments
WHERE
  id = sqlc.arg ('payment_id')
  AND (
    sqlc.arg ('include_deleted')::BOOLEAN
    OR deleted_at IS NULL
  );

-- name: GetPaymentByOrderId :one
SELECT
  id AS payment_id,
  order_id,
  method AS payment_method,
  status,
  amount,
  paid_at,
  transaction_no,
  bank_code,
  card_type,
  txn_ref,
  url_expires_at,
  vnpay_response_code,
  vnpay_pay_date,
  created_at,
  updated_at,
  deleted_at
FROM
  payments
WHERE
  order_id = sqlc.arg ('order_id')
  AND (
    sqlc.arg ('include_deleted')::BOOLEAN
    OR deleted_at IS NULL
  );

-- name: ListPayments :many
SELECT
  id AS payment_id,
  order_id,
  method AS payment_method,
  status,
  amount,
  paid_at,
  transaction_no,
  bank_code,
  card_type,
  txn_ref,
  vnpay_response_code,
  created_at,
  updated_at,
  deleted_at
FROM
  payments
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
    sqlc.narg ('status')::payment_status IS NULL
    OR status = sqlc.narg ('status')
  )
  AND (
    sqlc.narg ('payment_method')::payment_method IS NULL
    OR method = sqlc.narg ('payment_method')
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

-- name: CountPayments :one
SELECT
  COUNT(*)::BIGINT
FROM
  payments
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
    sqlc.narg ('status')::payment_status IS NULL
    OR status = sqlc.narg ('status')
  )
  AND (
    sqlc.narg ('payment_method')::payment_method IS NULL
    OR method = sqlc.narg ('payment_method')
  );

-- name: UpdatePaymentMethodByOrderId :one
UPDATE payments
SET
  method = sqlc.arg ('payment_method'),
  status = 'pending',
  paid_at = NULL
WHERE
  order_id = sqlc.arg ('order_id')
  AND deleted_at IS NULL
RETURNING
  id AS payment_id,
  order_id,
  method AS payment_method,
  status,
  amount,
  paid_at,
  transaction_no,
  bank_code,
  card_type,
  txn_ref,
  vnpay_response_code,
  created_at,
  updated_at,
  deleted_at;

-- name: UpdatePaymentStatusById :one
-- Optimistic concurrency: only updates if the current status equals
-- from_status. Returns 0 rows on a stale read or concurrent update.
UPDATE payments
SET
  status = sqlc.arg('status')::payment_status,
  paid_at = CASE
    WHEN sqlc.arg('status')::payment_status = 'paid'::payment_status
      THEN COALESCE(paid_at, NOW())
    ELSE paid_at
  END
WHERE
  id = sqlc.arg('payment_id')::uuid
  AND status = sqlc.arg('from_status')::payment_status
  AND deleted_at IS NULL
RETURNING
  id AS payment_id,
  order_id,
  method AS payment_method,
  status,
  amount,
  paid_at,
  transaction_no,
  bank_code,
  card_type,
  txn_ref,
  vnpay_response_code,
  created_at,
  updated_at,
  deleted_at;

-- name: UpdatePaymentVnpayFieldsByOrderId :one
-- Optimistic concurrency: when status is being changed (sqlc.narg('status')
-- IS NOT NULL), the current status must equal from_status. Updates that
-- only touch ancillary fields (transaction_no, bank_code, ...) bypass the
-- CAS check by passing status=NULL.
UPDATE payments
SET
  transaction_no = COALESCE(
    sqlc.narg ('transaction_no')::BIGINT,
    transaction_no
  ),
  bank_code = COALESCE(sqlc.narg ('bank_code')::VARCHAR, bank_code),
  card_type = COALESCE(sqlc.narg ('card_type')::VARCHAR, card_type),
  txn_ref = COALESCE(sqlc.narg ('txn_ref')::VARCHAR, txn_ref),
  vnpay_response_code = COALESCE(
    sqlc.narg ('vnpay_response_code')::BIGINT,
    vnpay_response_code
  ),
  status = COALESCE(sqlc.narg ('status')::payment_status, status),
  paid_at = CASE
    WHEN sqlc.narg ('status')::payment_status = 'paid' THEN COALESCE(paid_at, NOW())
    ELSE paid_at
  END,
  vnpay_pay_date = COALESCE(
    sqlc.narg ('vnpay_pay_date')::TIMESTAMPTZ,
    vnpay_pay_date
  ),
  vnpay_transaction_status = COALESCE(
    sqlc.narg ('vnpay_transaction_status')::BIGINT,
    vnpay_transaction_status
  )
WHERE
  order_id = sqlc.arg ('order_id')
  AND deleted_at IS NULL
  AND (
    sqlc.narg ('status')::payment_status IS NULL
    OR status = sqlc.arg ('from_status')
  )
RETURNING
  id AS payment_id,
  order_id,
  method AS payment_method,
  status,
  amount,
  paid_at,
  transaction_no,
  bank_code,
  card_type,
  txn_ref,
  vnpay_response_code,
  vnpay_pay_date,
  vnpay_transaction_status,
  created_at,
  updated_at,
  deleted_at;

-- name: SoftDeletePaymentById :one
UPDATE payments
SET
  deleted_at = COALESCE(deleted_at, NOW())
WHERE
  id = sqlc.arg ('payment_id')
RETURNING
  id AS payment_id,
  order_id,
  method AS payment_method,
  status,
  amount,
  paid_at,
  transaction_no,
  bank_code,
  card_type,
  txn_ref,
  vnpay_response_code,
  created_at,
  updated_at,
  deleted_at;

-- name: RestorePaymentById :one
UPDATE payments
SET
  deleted_at = NULL
WHERE
  id = sqlc.arg ('payment_id')
RETURNING
  id AS payment_id,
  order_id,
  method AS payment_method,
  status,
  amount,
  paid_at,
  transaction_no,
  bank_code,
  card_type,
  txn_ref,
  vnpay_response_code,
  created_at,
  updated_at,
  deleted_at;

-- name: GetPaymentByTxnRef :one
SELECT
  id AS payment_id,
  order_id,
  method AS payment_method,
  status,
  amount,
  paid_at,
  transaction_no,
  bank_code,
  card_type,
  txn_ref,
  vnpay_response_code,
  vnpay_pay_date,
  created_at,
  updated_at,
  deleted_at
FROM
  payments
WHERE
  txn_ref = sqlc.arg ('txn_ref')
  AND deleted_at IS NULL;

-- name: SetPaymentTxnRefAndExpiry :one
UPDATE payments
SET
  txn_ref = sqlc.arg ('txn_ref'),
  url_expires_at = sqlc.arg ('url_expires_at')
WHERE
  order_id = sqlc.arg ('order_id')
  AND deleted_at IS NULL
RETURNING
  id AS payment_id,
  order_id,
  method AS payment_method,
  status,
  amount,
  paid_at,
  transaction_no,
  bank_code,
  card_type,
  txn_ref,
  vnpay_response_code,
  url_expires_at,
  created_at,
  updated_at,
  deleted_at;

-- name: InsertVnpayIpnLog :one
INSERT INTO
  vnpay_ipn_logs (
    txn_ref,
    raw_payload,
    signature_valid,
    processed_status,
    rsp_code
  )
VALUES
  ($1, $2, $3, $4, $5)
RETURNING
  id AS log_id,
  txn_ref,
  raw_payload,
  signature_valid,
  processed_status,
  rsp_code,
  received_at;
