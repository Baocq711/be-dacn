DROP INDEX IF EXISTS idx_products_slug_trgm;

DROP INDEX IF EXISTS idx_products_name_trgm;

DROP INDEX IF EXISTS idx_products_search_vector;

DROP TRIGGER IF EXISTS trg_products_search_vector ON products;

DROP FUNCTION IF EXISTS products_search_vector_update ();

ALTER TABLE products
DROP COLUMN IF EXISTS search_vector;
