DROP TRIGGER IF EXISTS update_flash_sales_modtime ON flash_sales;

DROP TRIGGER IF EXISTS update_promotions_modtime ON promotions;

DROP TRIGGER IF EXISTS update_reviews_modtime ON reviews;

DROP TRIGGER IF EXISTS update_variants_modtime ON variants;

DROP TRIGGER IF EXISTS update_products_modtime ON products;

DROP TRIGGER IF EXISTS update_tags_modtime ON tags;

DROP TRIGGER IF EXISTS update_categories_modtime ON categories;

DROP TABLE IF EXISTS virtual_try_on;

DROP TABLE IF EXISTS bulk_discount_tiers;

DROP TABLE IF EXISTS flash_sale_items;

DROP TABLE IF EXISTS flash_sales;

DROP TABLE IF EXISTS stock_movements;

DROP TABLE IF EXISTS promotion_categories;

DROP TABLE IF EXISTS promotion_usages;

DROP TABLE IF EXISTS promotion_products;

DROP TABLE IF EXISTS promotions;

DROP TABLE IF EXISTS reviews;

DROP TABLE IF EXISTS variants;

DROP TABLE IF EXISTS product_tags;

DROP TABLE IF EXISTS products;

DROP TABLE IF EXISTS tags;

DROP TABLE IF EXISTS categories;

DROP TYPE IF EXISTS flash_sale_status;

DROP TYPE IF EXISTS stock_movement_type;

DROP TYPE IF EXISTS promotion_target_type;

DROP TYPE IF EXISTS discount_type;

DROP FUNCTION IF EXISTS update_modified_column ();

DROP EXTENSION IF EXISTS postgis;

DROP EXTENSION IF EXISTS ltree;
