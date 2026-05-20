CREATE TYPE return_status AS ENUM(
  'pending_approval',
  'approved',
  'rejected',
  'received',
  'refunded',
  'cancelled'
);

CREATE TYPE return_reason_code AS ENUM(
  'wrong_size',
  'wrong_item',
  'defective',
  'not_as_described',
  'damaged_in_transit',
  'changed_mind',
  'other'
);

CREATE TYPE refund_method AS ENUM('original', 'loyalty');

CREATE TYPE return_item_condition AS ENUM('new', 'used', 'damaged');

CREATE TABLE IF NOT EXISTS return_requests (
  id UUID NOT NULL DEFAULT uuidv7 (),
  order_id UUID NOT NULL,
  user_id UUID NOT NULL,
  status return_status NOT NULL DEFAULT 'pending_approval',
  reason_code return_reason_code NOT NULL,
  reason_text TEXT,
  photos TEXT[] NOT NULL DEFAULT '{}',
  admin_note TEXT,
  refund_method refund_method NOT NULL DEFAULT 'original',
  refund_amount BIGINT NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT pk_return_requests PRIMARY KEY (id),
  CONSTRAINT fk_return_requests__order_id FOREIGN KEY (order_id) REFERENCES orders (id) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT ck_return_requests__refund_amount_non_negative CHECK (refund_amount >= 0)
);

CREATE INDEX IF NOT EXISTS idx_return_requests__order_id ON return_requests (order_id);

CREATE INDEX IF NOT EXISTS idx_return_requests__user_id_created_at ON return_requests (user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_return_requests__status_created_at ON return_requests (status, created_at DESC);

CREATE TABLE IF NOT EXISTS return_request_items (
  id UUID NOT NULL DEFAULT uuidv7 (),
  return_request_id UUID NOT NULL,
  order_item_id UUID NOT NULL,
  quantity BIGINT NOT NULL,
  item_condition return_item_condition NOT NULL DEFAULT 'new',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT pk_return_request_items PRIMARY KEY (id),
  CONSTRAINT fk_return_request_items__return_request_id FOREIGN KEY (return_request_id) REFERENCES return_requests (id) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT fk_return_request_items__order_item_id FOREIGN KEY (order_item_id) REFERENCES order_items (id) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT ck_return_request_items__quantity_positive CHECK (quantity > 0),
  CONSTRAINT uq_return_request_items__request_item UNIQUE (return_request_id, order_item_id)
);

CREATE INDEX IF NOT EXISTS idx_return_request_items__return_request_id ON return_request_items (return_request_id);

CREATE INDEX IF NOT EXISTS idx_return_request_items__order_item_id ON return_request_items (order_item_id);

CREATE TRIGGER trg_return_requests__set_updated_at BEFORE
UPDATE ON return_requests FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();
