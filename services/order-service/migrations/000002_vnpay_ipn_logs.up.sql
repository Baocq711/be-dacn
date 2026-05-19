CREATE TABLE IF NOT EXISTS vnpay_ipn_logs (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  txn_ref TEXT,
  raw_payload JSONB NOT NULL,
  signature_valid BOOLEAN NOT NULL,
  processed_status TEXT NOT NULL,
  rsp_code TEXT NOT NULL,
  received_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS ix_vnpay_ipn_logs__txn_ref
  ON vnpay_ipn_logs (txn_ref)
  WHERE txn_ref IS NOT NULL;

CREATE INDEX IF NOT EXISTS ix_vnpay_ipn_logs__received_at
  ON vnpay_ipn_logs (received_at DESC);
