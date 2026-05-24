-- name: GetAllProducts :many
SELECT
  p.id AS product_id,
  p.name,
  p.slug,
  p.base_price,
  p.images,
  p.is_active,
  p.created_at,
  p.updated_at
FROM
  products p
WHERE
  (
    sqlc.narg ('search')::text IS NULL
    OR p.name ILIKE '%' || sqlc.narg ('search') || '%'
  )
  AND (
    sqlc.narg ('category_id')::uuid IS NULL
    OR p.category_id = sqlc.narg ('category_id')::uuid
  )
  AND (
    sqlc.narg ('category_path')::ltree IS NULL
    OR p.category_id IN (
      SELECT
        c.id
      FROM
        categories c
      WHERE
        c.path <@ sqlc.narg ('category_path')::ltree
        AND c.deleted_at IS NULL
    )
  )
  AND p.deleted_at IS NULL
ORDER BY
  CASE
    WHEN sqlc.narg ('order_by')::text = 'base_price'
    AND sqlc.narg ('order')::text = 'asc' THEN p.base_price
  END ASC,
  CASE
    WHEN sqlc.narg ('order_by')::text = 'base_price'
    AND sqlc.narg ('order')::text = 'desc' THEN p.base_price
  END DESC,
  CASE
    WHEN sqlc.narg ('order_by')::text = 'slug'
    AND sqlc.narg ('order')::text = 'asc' THEN p.slug
  END ASC,
  CASE
    WHEN sqlc.narg ('order_by')::text = 'slug'
    AND sqlc.narg ('order')::text = 'desc' THEN p.slug
  END DESC,
  p.created_at DESC
LIMIT
  sqlc.arg ('limit')::BIGINT
OFFSET
  sqlc.arg ('offset')::BIGINT;

-- name: CountProducts :one
SELECT
  COUNT(*)
FROM
  products p
WHERE
  (
    sqlc.narg ('search')::text IS NULL
    OR p.name ILIKE '%' || sqlc.narg ('search') || '%'
  )
  AND (
    sqlc.narg ('category_id')::uuid IS NULL
    OR p.category_id = sqlc.narg ('category_id')::uuid
  )
  AND (
    sqlc.narg ('category_path')::ltree IS NULL
    OR p.category_id IN (
      SELECT
        c.id
      FROM
        categories c
      WHERE
        c.path <@ sqlc.narg ('category_path')::ltree
        AND c.deleted_at IS NULL
    )
  )
  AND p.deleted_at IS NULL;

-- name: CreateProduct :one
INSERT INTO
  products (
    id,
    category_id,
    name,
    slug,
    description,
    base_price,
    attributes,
    images
  )
VALUES
  (
    COALESCE(sqlc.narg ('product_id')::uuid, UUIDV7()),
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7
  )
RETURNING
  id AS product_id,
  category_id,
  name,
  slug,
  description,
  base_price,
  attributes,
  images,
  is_active,
  created_at,
  updated_at;

-- name: CheckProductSlugExists :one
SELECT
  EXISTS (
    SELECT
      1
    FROM
      products
    WHERE
      slug = $1
      AND deleted_at IS NULL
  );

-- name: GetProductById :one
SELECT
  p.id AS product_id,
  p.category_id,
  p.name,
  p.slug,
  p.description,
  p.base_price,
  p.attributes,
  p.images,
  p.is_active,
  p.created_at,
  p.updated_at
FROM
  products p
WHERE
  p.id = sqlc.arg ('product_id')
  AND p.deleted_at IS NULL;

-- name: GetProductBySlug :one
SELECT
  p.id AS product_id,
  p.category_id,
  p.name,
  p.slug,
  p.description,
  p.base_price,
  p.attributes,
  p.images,
  p.is_active,
  p.created_at,
  p.updated_at
FROM
  products p
WHERE
  p.slug = $1
  AND p.deleted_at IS NULL;

-- name: UpdateProduct :one
UPDATE products
SET
  name = COALESCE(sqlc.narg ('name'), name),
  description = COALESCE(sqlc.narg ('description'), description),
  base_price = COALESCE(sqlc.narg ('base_price'), base_price),
  attributes = COALESCE(sqlc.narg ('attributes'), attributes),
  images = COALESCE(sqlc.narg ('images'), images),
  category_id = COALESCE(sqlc.narg ('category_id'), category_id),
  is_active = COALESCE(sqlc.narg ('is_active'), is_active)
WHERE
  id = sqlc.arg ('product_id')
  AND deleted_at IS NULL
RETURNING
  id AS product_id,
  category_id,
  name,
  slug,
  description,
  base_price,
  attributes,
  images,
  is_active,
  created_at,
  updated_at;

-- name: DeleteProduct :exec
UPDATE products
SET
  deleted_at = NOW()
WHERE
  id = sqlc.arg ('product_id')
  AND deleted_at IS NULL;

-- name: CheckProductExists :one
SELECT
  EXISTS (
    SELECT
      1
    FROM
      products
    WHERE
      id = sqlc.arg ('product_id')
      AND deleted_at IS NULL
  );

-- name: GetProductsByIds :many
SELECT
  p.id AS product_id,
  p.category_id,
  p.name,
  p.slug,
  p.description,
  p.base_price,
  p.attributes,
  p.images,
  p.is_active,
  p.created_at,
  p.updated_at
FROM
  products p
WHERE
  p.id = ANY (sqlc.arg ('product_ids')::UUID[])
  AND p.deleted_at IS NULL
ORDER BY
  p.id;

-- name: SearchProducts :many
SELECT
  p.id AS product_id,
  p.name,
  p.slug,
  p.base_price,
  p.images,
  p.is_active,
  p.created_at,
  p.updated_at
FROM
  products p
WHERE
  (
    sqlc.narg ('search')::text IS NULL
    OR p.search_vector @@ PLAINTO_TSQUERY('simple', unaccent (sqlc.narg ('search')::text))
    OR p.name ILIKE '%' || sqlc.narg ('search') || '%'
  )
  AND (
    sqlc.narg ('category_id')::uuid IS NULL
    OR p.category_id = sqlc.narg ('category_id')::uuid
  )
  AND (
    sqlc.narg ('category_path')::ltree IS NULL
    OR p.category_id IN (
      SELECT
        c.id
      FROM
        categories c
      WHERE
        c.path <@ sqlc.narg ('category_path')::ltree
        AND c.deleted_at IS NULL
    )
  )
  AND (
    sqlc.narg ('min_price')::bigint IS NULL
    OR p.base_price >= sqlc.narg ('min_price')::bigint
  )
  AND (
    sqlc.narg ('max_price')::bigint IS NULL
    OR p.base_price <= sqlc.narg ('max_price')::bigint
  )
  AND (
    sqlc.narg ('tag_ids')::UUID[] IS NULL
    OR EXISTS (
      SELECT
        1
      FROM
        product_tags pt
      WHERE
        pt.product_id = p.id
        AND pt.tag_id = ANY (sqlc.narg ('tag_ids')::UUID[])
    )
  )
  AND (
    sqlc.narg ('in_stock_only')::bool IS NULL
    OR sqlc.narg ('in_stock_only')::bool = FALSE
    OR EXISTS (
      SELECT
        1
      FROM
        variants v
      WHERE
        v.product_id = p.id
        AND v.deleted_at IS NULL
        AND (v.stock - v.reserved_stock) > 0
    )
  )
  AND (
    sqlc.narg ('on_sale_only')::bool IS NULL
    OR sqlc.narg ('on_sale_only')::bool = FALSE
    OR EXISTS (
      SELECT
        1
      FROM
        flash_sale_items fsi
        JOIN flash_sales fs ON fs.id = fsi.flash_sale_id
        JOIN variants v ON v.id = fsi.variant_id
      WHERE
        v.product_id = p.id
        AND fs.deleted_at IS NULL
        AND fs.is_active = TRUE
        AND NOW() BETWEEN fs.start_time AND fs.end_time
        AND fsi.sold_count < fsi.stock_limit
    )
  )
  AND (
    sqlc.narg ('min_rating')::numeric IS NULL
    OR COALESCE(
      (
        SELECT
          AVG(r.rating)::numeric
        FROM
          reviews r
        WHERE
          r.product_id = p.id
          AND r.is_approved = TRUE
          AND r.deleted_at IS NULL
      ),
      0
    ) >= sqlc.narg ('min_rating')::numeric
  )
  AND p.deleted_at IS NULL
ORDER BY
  CASE
    WHEN sqlc.narg ('order_by')::text = 'relevance'
    AND sqlc.narg ('search')::text IS NOT NULL THEN TS_RANK(
      p.search_vector,
      PLAINTO_TSQUERY('simple', unaccent (sqlc.narg ('search')::text))
    )
  END DESC,
  CASE
    WHEN sqlc.narg ('order_by')::text = 'price'
    AND sqlc.narg ('order')::text = 'asc' THEN p.base_price
  END ASC,
  CASE
    WHEN sqlc.narg ('order_by')::text = 'price'
    AND sqlc.narg ('order')::text = 'desc' THEN p.base_price
  END DESC,
  CASE
    WHEN sqlc.narg ('order_by')::text = 'newest' THEN p.created_at
  END DESC,
  p.created_at DESC
LIMIT
  sqlc.arg ('limit')::BIGINT
OFFSET
  sqlc.arg ('offset')::BIGINT;

-- name: CountSearchProducts :one
SELECT
  COUNT(*)
FROM
  products p
WHERE
  (
    sqlc.narg ('search')::text IS NULL
    OR p.search_vector @@ PLAINTO_TSQUERY('simple', unaccent (sqlc.narg ('search')::text))
    OR p.name ILIKE '%' || sqlc.narg ('search') || '%'
  )
  AND (
    sqlc.narg ('category_id')::uuid IS NULL
    OR p.category_id = sqlc.narg ('category_id')::uuid
  )
  AND (
    sqlc.narg ('category_path')::ltree IS NULL
    OR p.category_id IN (
      SELECT
        c.id
      FROM
        categories c
      WHERE
        c.path <@ sqlc.narg ('category_path')::ltree
        AND c.deleted_at IS NULL
    )
  )
  AND (
    sqlc.narg ('min_price')::bigint IS NULL
    OR p.base_price >= sqlc.narg ('min_price')::bigint
  )
  AND (
    sqlc.narg ('max_price')::bigint IS NULL
    OR p.base_price <= sqlc.narg ('max_price')::bigint
  )
  AND (
    sqlc.narg ('tag_ids')::UUID[] IS NULL
    OR EXISTS (
      SELECT
        1
      FROM
        product_tags pt
      WHERE
        pt.product_id = p.id
        AND pt.tag_id = ANY (sqlc.narg ('tag_ids')::UUID[])
    )
  )
  AND (
    sqlc.narg ('in_stock_only')::bool IS NULL
    OR sqlc.narg ('in_stock_only')::bool = FALSE
    OR EXISTS (
      SELECT
        1
      FROM
        variants v
      WHERE
        v.product_id = p.id
        AND v.deleted_at IS NULL
        AND (v.stock - v.reserved_stock) > 0
    )
  )
  AND (
    sqlc.narg ('on_sale_only')::bool IS NULL
    OR sqlc.narg ('on_sale_only')::bool = FALSE
    OR EXISTS (
      SELECT
        1
      FROM
        flash_sale_items fsi
        JOIN flash_sales fs ON fs.id = fsi.flash_sale_id
        JOIN variants v ON v.id = fsi.variant_id
      WHERE
        v.product_id = p.id
        AND fs.deleted_at IS NULL
        AND fs.is_active = TRUE
        AND NOW() BETWEEN fs.start_time AND fs.end_time
        AND fsi.sold_count < fsi.stock_limit
    )
  )
  AND (
    sqlc.narg ('min_rating')::numeric IS NULL
    OR COALESCE(
      (
        SELECT
          AVG(r.rating)::numeric
        FROM
          reviews r
        WHERE
          r.product_id = p.id
          AND r.is_approved = TRUE
          AND r.deleted_at IS NULL
      ),
      0
    ) >= sqlc.narg ('min_rating')::numeric
  )
  AND p.deleted_at IS NULL;

-- name: AutocompleteProducts :many
SELECT
  p.id AS product_id,
  p.name,
  p.slug,
  p.base_price,
  p.images,
  similarity (p.name, sqlc.arg ('prefix')::text) AS sim_score
FROM
  products p
WHERE
  p.deleted_at IS NULL
  AND p.is_active = TRUE
  AND (
    p.name ILIKE sqlc.arg ('prefix') || '%'
    OR p.name % sqlc.arg ('prefix')::text
  )
ORDER BY
  similarity (p.name, sqlc.arg ('prefix')::text) DESC,
  p.name ASC
LIMIT
  sqlc.arg ('limit')::BIGINT;
