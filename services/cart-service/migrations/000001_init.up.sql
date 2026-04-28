CREATE OR REPLACE FUNCTION update_modified_column () RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TYPE cart_status AS ENUM('ACTIVE', 'CHECKED_OUT', 'ABANDONED');

CREATE TABLE IF NOT EXISTS carts (
  id UUID DEFAULT uuidv7 (),
  user_id UUID NOT NULL,
  name TEXT NOT NULL DEFAULT 'Giỏ hàng',
  status cart_status NOT NULL DEFAULT 'ACTIVE',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT "carts_pkey" PRIMARY KEY ("id")
);

CREATE INDEX idx_carts_user_id ON carts (user_id);

CREATE INDEX idx_carts_status ON carts (status);

CREATE TRIGGER update_carts_modtime BEFORE
UPDATE ON carts FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();

CREATE TABLE IF NOT EXISTS cart_items (
  id UUID DEFAULT uuidv7 (),
  cart_id UUID NOT NULL,
  variant_id UUID NOT NULL,
  quantity BIGINT NOT NULL DEFAULT 1,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT "pk_cart_items" PRIMARY KEY ("id"),
  CONSTRAINT "fk_cart_items_cart" FOREIGN KEY (cart_id) REFERENCES carts (id) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT "uq_cart_items_cart_variant" UNIQUE (cart_id, variant_id),
  CONSTRAINT "chk_cart_items_quantity" CHECK (quantity > 0)
);

CREATE INDEX idx_cart_items_cart_id ON cart_items (cart_id);

CREATE TRIGGER update_cart_items_modtime BEFORE
UPDATE ON cart_items FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();
