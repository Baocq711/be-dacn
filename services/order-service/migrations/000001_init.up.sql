
CREATE OR REPLACE FUNCTION update_modified_column () RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TYPE order_status AS ENUM(
  'PENDING',
  'CONFIRMED',
  'PACKING',
  'HANDED_TO_CARRIER',
  'DELIVERING',
  'COMPLETED',
  'CANCELLED',
  'RETURNED',
  'REFUNDED'
);

CREATE TYPE order_type AS ENUM('STANDARD', 'EXCHANGE', 'RETURN');

CREATE TYPE item_type AS ENUM('SALE', 'RETURN', 'EXCHANGE');

CREATE TYPE payment_method AS ENUM(
  'COD',
  'BANK_TRANSFER',
  'CREDIT_CARD',
  'E_WALLET',
  'VNPAY'
);

CREATE TYPE payment_status AS ENUM('PENDING', 'PAID', 'FAILED', 'REFUNDED');

CREATE TYPE shipment_status AS ENUM(
  'PENDING',
  'SHIPPED',
  'IN_TRANSIT',
  'DELIVERED',
  'RETURNED'
);

CREATE TYPE relation_type AS ENUM('EXCHANGE', 'RETURN', 'SPLIT', 'MERGE');

CREATE TABLE IF NOT EXISTS orders (
  id UUID NOT NULL DEFAULT uuidv7 (),
  user_id UUID NOT NULL,
  status order_status NOT NULL DEFAULT 'PENDING',
  order_type order_type NOT NULL DEFAULT 'STANDARD',
  total_products_price BIGINT NOT NULL,
  shipment_fee BIGINT NOT NULL DEFAULT 0,
  voucher_discount BIGINT NOT NULL DEFAULT 0,
  point_discount BIGINT NOT NULL DEFAULT 0,
  final_amount BIGINT NOT NULL,
  shipment_address JSONB NOT NULL,
  payment_method payment_method NOT NULL,
  note TEXT,
  reason TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ,
  idempotency_key UUID,
  expires_at TIMESTAMPTZ,
  CONSTRAINT pk_orders PRIMARY KEY (id),
  CONSTRAINT ck_orders__total_products_price_non_negative CHECK (total_products_price >= 0),
  CONSTRAINT ck_orders__shipment_fee_non_negative CHECK (shipment_fee >= 0),
  CONSTRAINT ck_orders__voucher_discount_non_negative CHECK (voucher_discount >= 0),
  CONSTRAINT ck_orders__point_discount_non_negative CHECK (point_discount >= 0),
  CONSTRAINT ck_orders__final_amount_non_negative CHECK (final_amount >= 0),
  CONSTRAINT ck_orders__shipment_address_object CHECK (jsonb_typeof(shipment_address) = 'object')
);

CREATE INDEX IF NOT EXISTS idx_orders__user_id_created_at ON orders (user_id, created_at DESC)
WHERE
  deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_orders__status_created_at ON orders (status, created_at DESC)
WHERE
  deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_orders__order_type_created_at ON orders (order_type, created_at DESC)
WHERE
  deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_orders__payment_method_created_at ON orders (payment_method, created_at DESC)
WHERE
  deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_orders__deleted_at ON orders (deleted_at);

CREATE UNIQUE INDEX IF NOT EXISTS uq_orders__user_id_idempotency_key ON orders (user_id, idempotency_key)
WHERE
  idempotency_key IS NOT NULL
  AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_orders__expires_at ON orders (expires_at)
WHERE
  expires_at IS NOT NULL
  AND deleted_at IS NULL;

CREATE TRIGGER trg_orders__set_updated_at BEFORE
UPDATE ON orders FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();

CREATE TABLE IF NOT EXISTS order_status_histories (
  id UUID NOT NULL DEFAULT uuidv7 (),
  order_id UUID NOT NULL,
  from_status order_status,
  to_status order_status NOT NULL,
  reason TEXT,
  actor_id UUID,
  request_id UUID,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT pk_order_status_histories PRIMARY KEY (id),
  CONSTRAINT fk_order_status_histories__order_id FOREIGN KEY (order_id) REFERENCES orders (id) ON DELETE CASCADE ON UPDATE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_order_status_histories__order_id_created_at ON order_status_histories (order_id, created_at DESC);

CREATE TABLE IF NOT EXISTS order_items (
  id UUID NOT NULL DEFAULT uuidv7 (),
  order_id UUID NOT NULL,
  product_id UUID NOT NULL,
  variant_id UUID NOT NULL,
  product_name TEXT NOT NULL,
  sku TEXT NOT NULL,
  images TEXT[] NOT NULL DEFAULT '{}',
  original_price BIGINT NOT NULL,
  applied_discount BIGINT NOT NULL DEFAULT 0,
  final_price BIGINT NOT NULL,
  quantity BIGINT NOT NULL,
  item_type item_type NOT NULL DEFAULT 'SALE',
  linked_item_id UUID,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT pk_order_items PRIMARY KEY (id),
  CONSTRAINT fk_order_items__order_id FOREIGN KEY (order_id) REFERENCES orders (id) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT fk_order_items__linked_item_id FOREIGN KEY (linked_item_id) REFERENCES order_items (id) ON DELETE SET NULL ON UPDATE CASCADE,
  CONSTRAINT ck_order_items__original_price_non_negative CHECK (original_price >= 0),
  CONSTRAINT ck_order_items__applied_discount_non_negative CHECK (applied_discount >= 0),
  CONSTRAINT ck_order_items__final_price_non_negative CHECK (final_price >= 0),
  CONSTRAINT ck_order_items__quantity_positive CHECK (quantity > 0)
);

CREATE INDEX IF NOT EXISTS idx_order_items__order_id ON order_items (order_id);

CREATE INDEX IF NOT EXISTS idx_order_items__product_id ON order_items (product_id);

CREATE INDEX IF NOT EXISTS idx_order_items__variant_id ON order_items (variant_id);

CREATE INDEX IF NOT EXISTS idx_order_items__item_type ON order_items (item_type);

CREATE INDEX IF NOT EXISTS idx_order_items__linked_item_id ON order_items (linked_item_id);

CREATE TABLE IF NOT EXISTS payments (
  id UUID NOT NULL DEFAULT uuidv7 (),
  order_id UUID NOT NULL,
  method payment_method NOT NULL,
  status payment_status NOT NULL DEFAULT 'PENDING',
  amount BIGINT NOT NULL,
  paid_at TIMESTAMPTZ,
  transaction_no VARCHAR(255),
  bank_code VARCHAR(50),
  card_type VARCHAR(50),
  txn_ref VARCHAR(255),
  vnpay_response_code VARCHAR(10),
  vnpay_pay_date VARCHAR(14),
  vnpay_transaction_status VARCHAR(10),
  url_expires_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ,
  CONSTRAINT pk_payments PRIMARY KEY (id),
  CONSTRAINT fk_payments__order_id FOREIGN KEY (order_id) REFERENCES orders (id) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT uq_payments__order_id UNIQUE (order_id),
  CONSTRAINT ck_payments__amount_non_negative CHECK (amount >= 0)
);

CREATE INDEX IF NOT EXISTS idx_payments__status_created_at ON payments (status, created_at DESC)
WHERE
  deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_payments__method_created_at ON payments (method, created_at DESC)
WHERE
  deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_payments__deleted_at ON payments (deleted_at);

CREATE UNIQUE INDEX IF NOT EXISTS uq_payments__txn_ref ON payments (txn_ref)
WHERE
  txn_ref IS NOT NULL
  AND txn_ref <> '';

CREATE UNIQUE INDEX IF NOT EXISTS uq_payments__transaction_no ON payments (transaction_no)
WHERE
  transaction_no IS NOT NULL
  AND transaction_no <> '';

CREATE TRIGGER trg_payments__set_updated_at BEFORE
UPDATE ON payments FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();

CREATE TABLE IF NOT EXISTS shipments (
  id UUID NOT NULL DEFAULT uuidv7 (),
  order_id UUID NOT NULL,
  carrier TEXT,
  tracking_number TEXT,
  status shipment_status NOT NULL DEFAULT 'PENDING',
  shipped_at TIMESTAMPTZ,
  delivered_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ,
  CONSTRAINT pk_shipments PRIMARY KEY (id),
  CONSTRAINT fk_shipments__order_id FOREIGN KEY (order_id) REFERENCES orders (id) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT uq_shipments__order_id UNIQUE (order_id)
);

CREATE INDEX IF NOT EXISTS idx_shipments__status_created_at ON shipments (status, created_at DESC)
WHERE
  deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_shipments__carrier ON shipments (carrier)
WHERE
  carrier IS NOT NULL
  AND carrier <> '';

CREATE INDEX IF NOT EXISTS idx_shipments__deleted_at ON shipments (deleted_at);

CREATE UNIQUE INDEX IF NOT EXISTS uq_shipments__tracking_number ON shipments (tracking_number)
WHERE
  tracking_number IS NOT NULL
  AND tracking_number <> '';

CREATE TRIGGER trg_shipments__set_updated_at BEFORE
UPDATE ON shipments FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();

CREATE TABLE IF NOT EXISTS order_relations (
  id UUID NOT NULL DEFAULT uuidv7 (),
  source_order_id UUID NOT NULL,
  target_order_id UUID NOT NULL,
  type relation_type NOT NULL DEFAULT 'EXCHANGE',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT pk_order_relations PRIMARY KEY (id),
  CONSTRAINT fk_order_relations__source_order_id FOREIGN KEY (source_order_id) REFERENCES orders (id) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT fk_order_relations__target_order_id FOREIGN KEY (target_order_id) REFERENCES orders (id) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT uq_order_relations__source_target_type UNIQUE (source_order_id, target_order_id, type),
  CONSTRAINT ck_order_relations__source_target_different CHECK (source_order_id <> target_order_id)
);

CREATE INDEX IF NOT EXISTS idx_order_relations__source_order_id ON order_relations (source_order_id);

CREATE INDEX IF NOT EXISTS idx_order_relations__target_order_id ON order_relations (target_order_id);

