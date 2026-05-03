CREATE EXTENSION IF NOT EXISTS ltree;

CREATE TYPE discount_type AS ENUM('percentage', 'fixed_amount');

CREATE TYPE promotion_target_type AS ENUM('product', 'order', 'category');

CREATE TYPE stock_movement_type AS ENUM(
  'restock',
  'reserve',
  'release',
  'deduct',
  'adjustment',
  'return'
);

CREATE TYPE flash_sale_status AS ENUM('scheduled', 'active', 'ended');

CREATE OR REPLACE FUNCTION update_modified_column () RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TABLE IF NOT EXISTS categories (
  id UUID DEFAULT uuidv7 (),
  name TEXT NOT NULL,
  slug TEXT NOT NULL,
  path ltree NOT NULL,
  level SMALLINT NOT NULL DEFAULT 1,
  is_active BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ,
  CONSTRAINT pk_categories PRIMARY KEY (id)
);

CREATE TABLE IF NOT EXISTS tags (
  id UUID DEFAULT uuidv7 (),
  name TEXT NOT NULL,
  slug TEXT NOT NULL,
  description TEXT,
  icon TEXT,
  color TEXT,
  is_active BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ,
  CONSTRAINT pk_tags PRIMARY KEY (id)
);

CREATE TABLE IF NOT EXISTS products (
  id UUID DEFAULT uuidv7 (),
  category_id UUID,
  name TEXT NOT NULL,
  slug TEXT NOT NULL,
  description TEXT,
  base_price BIGINT NOT NULL,
  images TEXT[] NOT NULL DEFAULT '{}',
  attributes JSONB NOT NULL DEFAULT '{}',
  is_active BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ,
  CONSTRAINT pk_products PRIMARY KEY (id),
  CONSTRAINT fk_products_category FOREIGN KEY (category_id) REFERENCES categories (id),
  CONSTRAINT ck_products_base_price CHECK (base_price >= 0)
);

CREATE TABLE IF NOT EXISTS product_tags (
  product_id UUID NOT NULL,
  tag_id UUID NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT pk_product_tags PRIMARY KEY (product_id, tag_id),
  CONSTRAINT fk_product_tags_product FOREIGN KEY (product_id) REFERENCES products (id),
  CONSTRAINT fk_product_tags_tag FOREIGN KEY (tag_id) REFERENCES tags (id)
);

CREATE TABLE IF NOT EXISTS variants (
  id UUID DEFAULT uuidv7 (),
  product_id UUID NOT NULL,
  sku TEXT NOT NULL,
  name TEXT NOT NULL,
  price BIGINT NOT NULL,
  images TEXT[] NOT NULL DEFAULT '{}',
  attributes JSONB NOT NULL DEFAULT '{}'::jsonb,
  stock BIGINT NOT NULL DEFAULT 0,
  reserved_stock BIGINT NOT NULL DEFAULT 0,
  low_stock_threshold BIGINT NOT NULL DEFAULT 10,
  allow_pre_order BOOL NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ,
  CONSTRAINT pk_variants PRIMARY KEY (id),
  CONSTRAINT fk_variants_product FOREIGN KEY (product_id) REFERENCES products (id),
  CONSTRAINT ck_variants_price CHECK (price > 0),
  CONSTRAINT ck_variants_stock CHECK (stock >= 0),
  CONSTRAINT ck_variants_reserved_stock CHECK (reserved_stock >= 0),
  CONSTRAINT ck_variants_low_stock_threshold CHECK (low_stock_threshold >= 0),
  CONSTRAINT ck_variants_reserved_lte_stock CHECK (
    reserved_stock <= stock
    OR allow_pre_order = TRUE
  )
);

CREATE TABLE IF NOT EXISTS reviews (
  id UUID DEFAULT uuidv7 (),
  product_id UUID NOT NULL,
  user_id UUID NOT NULL,
  order_id UUID NOT NULL,
  rating SMALLINT NOT NULL,
  comment TEXT,
  images TEXT[] NOT NULL DEFAULT '{}',
  is_approved BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ,
  CONSTRAINT pk_reviews PRIMARY KEY (id),
  CONSTRAINT fk_reviews_product FOREIGN KEY (product_id) REFERENCES products (id),
  CONSTRAINT ck_reviews_rating CHECK (
    rating >= 1
    AND rating <= 5
  )
);

CREATE TABLE IF NOT EXISTS promotions (
  id UUID DEFAULT uuidv7 (),
  name TEXT NOT NULL,
  description TEXT,
  discount_type discount_type NOT NULL,
  discount_value BIGINT NOT NULL,
  target_type promotion_target_type NOT NULL,
  coupon_code TEXT,
  min_order_amount BIGINT NOT NULL DEFAULT 0,
  max_discount_amount BIGINT,
  usage_limit BIGINT,
  usage_count BIGINT NOT NULL DEFAULT 0,
  per_user_limit BIGINT DEFAULT NULL,
  start_date TIMESTAMPTZ NOT NULL,
  end_date TIMESTAMPTZ NOT NULL,
  is_active BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ,
  CONSTRAINT pk_promotions PRIMARY KEY (id),
  CONSTRAINT ck_promotions_discount_value CHECK (discount_value > 0),
  CONSTRAINT ck_promotions_dates CHECK (end_date > start_date),
  CONSTRAINT ck_promotions_percentage CHECK (
    discount_type != 'percentage'
    OR discount_value <= 100
  ),
  CONSTRAINT ck_promotions_target_min_order CHECK (
    target_type != 'order'
    OR min_order_amount >= 0
  )
);

CREATE TABLE IF NOT EXISTS promotion_products (
  promotion_id UUID NOT NULL,
  product_id UUID NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT pk_promotion_products PRIMARY KEY (promotion_id, product_id),
  CONSTRAINT fk_promotion_products_promotion FOREIGN KEY (promotion_id) REFERENCES promotions (id),
  CONSTRAINT fk_promotion_products_product FOREIGN KEY (product_id) REFERENCES products (id)
);

CREATE TABLE IF NOT EXISTS promotion_usages (
  id UUID DEFAULT uuidv7 (),
  promotion_id UUID NOT NULL,
  user_id UUID NOT NULL,
  order_id UUID NOT NULL,
  discount_amount BIGINT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT pk_promotion_usages PRIMARY KEY (id),
  CONSTRAINT fk_promotion_usages_promotion FOREIGN KEY (promotion_id) REFERENCES promotions (id)
);

CREATE TABLE IF NOT EXISTS promotion_categories (
  promotion_id UUID NOT NULL,
  category_id UUID NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT pk_promotion_categories PRIMARY KEY (promotion_id, category_id),
  CONSTRAINT fk_promotion_categories_promotion FOREIGN KEY (promotion_id) REFERENCES promotions (id),
  CONSTRAINT fk_promotion_categories_category FOREIGN KEY (category_id) REFERENCES categories (id)
);

CREATE TABLE IF NOT EXISTS stock_movements (
  id UUID NOT NULL DEFAULT uuidv7 () PRIMARY KEY,
  variant_id UUID NOT NULL REFERENCES variants (id) ON DELETE CASCADE,
  type stock_movement_type NOT NULL,
  delta BIGINT NOT NULL,
  stock_before BIGINT NOT NULL,
  stock_after BIGINT NOT NULL,
  reserved_stock_before BIGINT NOT NULL DEFAULT 0,
  reserved_stock_after BIGINT NOT NULL DEFAULT 0,
  order_id UUID,
  note TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS flash_sales (
  id UUID DEFAULT uuidv7 (),
  name TEXT NOT NULL,
  description TEXT,
  start_time TIMESTAMPTZ NOT NULL,
  end_time TIMESTAMPTZ NOT NULL,
  status flash_sale_status NOT NULL DEFAULT 'scheduled',
  is_active BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ,
  CONSTRAINT pk_flash_sales PRIMARY KEY (id),
  CONSTRAINT ck_flash_sales_times CHECK (end_time > start_time)
);

CREATE TABLE IF NOT EXISTS flash_sale_items (
  id UUID DEFAULT uuidv7 (),
  flash_sale_id UUID NOT NULL,
  variant_id UUID NOT NULL,
  flash_price BIGINT NOT NULL,
  original_price BIGINT NOT NULL,
  stock_limit BIGINT NOT NULL,
  sold_count BIGINT NOT NULL DEFAULT 0,
  CONSTRAINT pk_flash_sale_items PRIMARY KEY (id),
  CONSTRAINT fk_flash_sale_items_flash_sale FOREIGN KEY (flash_sale_id) REFERENCES flash_sales (id),
  CONSTRAINT uq_flash_sale_variant UNIQUE (flash_sale_id, variant_id),
  CONSTRAINT ck_flash_sale_items_prices CHECK (
    flash_price > 0
    AND original_price > 0
    AND flash_price < original_price
  ),
  CONSTRAINT ck_flash_sale_items_stock CHECK (
    stock_limit > 0
    AND sold_count >= 0
    AND sold_count <= stock_limit
  )
);

CREATE TABLE IF NOT EXISTS bulk_discount_tiers (
  id UUID DEFAULT uuidv7 (),
  product_id UUID REFERENCES products (id),
  category_id UUID REFERENCES categories (id),
  min_quantity BIGINT NOT NULL,
  discount_type discount_type NOT NULL,
  discount_value BIGINT NOT NULL,
  is_active BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ,
  CONSTRAINT pk_bulk_discount_tiers PRIMARY KEY (id),
  CONSTRAINT chk_one_target CHECK (
    (
      product_id IS NOT NULL
      AND category_id IS NULL
    )
    OR (
      product_id IS NULL
      AND category_id IS NOT NULL
    )
  ),
  CONSTRAINT ck_bulk_discount_tiers_min_quantity CHECK (min_quantity > 0),
  CONSTRAINT ck_bulk_discount_tiers_discount_value CHECK (discount_value > 0),
  CONSTRAINT ck_bulk_discount_tiers_percentage CHECK (
    discount_type != 'percentage'
    OR discount_value <= 100
  )
);

CREATE INDEX idx_categories_path ON categories USING GIST (path);

CREATE INDEX idx_categories_deleted_at ON categories (deleted_at);

CREATE UNIQUE INDEX uq_non_deleted_categories_slug ON categories (slug)
WHERE
  deleted_at IS NULL;

CREATE INDEX idx_tags_deleted_at ON tags (deleted_at);

CREATE UNIQUE INDEX uq_non_deleted_tags_slug ON tags (slug)
WHERE
  deleted_at IS NULL;

CREATE UNIQUE INDEX uq_non_deleted_products_slug ON products (slug)
WHERE
  deleted_at IS NULL;

CREATE INDEX idx_products_category ON products (category_id);

CREATE INDEX idx_products_attrs ON products USING GIN (attributes);

CREATE INDEX idx_product_tags_tag ON product_tags (tag_id);

CREATE UNIQUE INDEX uq_non_deleted_variants_sku ON variants (sku)
WHERE
  deleted_at IS NULL;

CREATE INDEX idx_variants_product ON variants (product_id);

CREATE INDEX idx_variants_sku ON variants (sku);

CREATE INDEX idx_reviews_product ON reviews (product_id)
WHERE
  is_approved = TRUE;

CREATE UNIQUE INDEX uq_non_deleted_reviews_product_user_order ON reviews (product_id, user_id, order_id)
WHERE
  deleted_at IS NULL;

CREATE UNIQUE INDEX uq_promotions_coupon_code_lower ON promotions (LOWER(coupon_code))
WHERE
  deleted_at IS NULL
  AND coupon_code IS NOT NULL;

CREATE INDEX idx_promotions_active_dates ON promotions (start_date, end_date)
WHERE
  deleted_at IS NULL
  AND is_active = TRUE;

CREATE INDEX idx_promotions_deleted_at ON promotions (deleted_at);

CREATE INDEX idx_promotion_products_product ON promotion_products (product_id);

CREATE INDEX idx_promotion_usages_promotion ON promotion_usages (promotion_id);

CREATE INDEX idx_promotion_usages_user ON promotion_usages (user_id);

CREATE UNIQUE INDEX uq_promotion_usages_promotion_order ON promotion_usages (promotion_id, order_id);

CREATE INDEX idx_promotion_usages_promotion_user ON promotion_usages (promotion_id, user_id);

CREATE INDEX idx_promotion_categories_category ON promotion_categories (category_id);

CREATE INDEX idx_stock_movements_variant_id ON stock_movements (variant_id);

CREATE INDEX idx_stock_movements_order_id ON stock_movements (order_id)
WHERE
  order_id IS NOT NULL;

CREATE INDEX idx_flash_sales_active ON flash_sales (start_time, end_time)
WHERE
  deleted_at IS NULL
  AND is_active = TRUE;

CREATE INDEX idx_flash_sales_deleted_at ON flash_sales (deleted_at);

CREATE INDEX idx_flash_sale_items_variant ON flash_sale_items (variant_id);

CREATE INDEX idx_bulk_discount_tiers_product ON bulk_discount_tiers (product_id)
WHERE
  deleted_at IS NULL;

CREATE INDEX idx_bulk_discount_tiers_category ON bulk_discount_tiers (category_id)
WHERE
  deleted_at IS NULL;

CREATE UNIQUE INDEX uq_bulk_discount_tiers_product_min_quantity ON bulk_discount_tiers (product_id, min_quantity)
WHERE
  deleted_at IS NULL
  AND product_id IS NOT NULL;

CREATE UNIQUE INDEX uq_bulk_discount_tiers_category_min_quantity ON bulk_discount_tiers (category_id, min_quantity)
WHERE
  deleted_at IS NULL
  AND category_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS virtual_try_on (
  id UUID DEFAULT uuidv7 (),
  user_id UUID NOT NULL,
  person_image_url TEXT NOT NULL,
  cloth_image_url TEXT NOT NULL,
  result_image_url TEXT NOT NULL,
  cloth_type TEXT NOT NULL,
  num_inference_steps BIGINT NOT NULL,
  processing_time DOUBLE PRECISION NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ,
  CONSTRAINT pk_virtual_try_on PRIMARY KEY (id)
);

CREATE INDEX idx_virtual_try_on_user ON virtual_try_on (user_id);

CREATE INDEX idx_virtual_try_on_deleted_at ON virtual_try_on (deleted_at);

CREATE TRIGGER update_categories_modtime BEFORE
UPDATE ON categories FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();

CREATE TRIGGER update_tags_modtime BEFORE
UPDATE ON tags FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();

CREATE TRIGGER update_products_modtime BEFORE
UPDATE ON products FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();

CREATE TRIGGER update_variants_modtime BEFORE
UPDATE ON variants FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();

CREATE TRIGGER update_reviews_modtime BEFORE
UPDATE ON reviews FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();

CREATE TRIGGER update_promotions_modtime BEFORE
UPDATE ON promotions FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();

CREATE TRIGGER update_flash_sales_modtime BEFORE
UPDATE ON flash_sales FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();

CREATE TRIGGER update_bulk_discount_tiers_modtime BEFORE
UPDATE ON bulk_discount_tiers FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();