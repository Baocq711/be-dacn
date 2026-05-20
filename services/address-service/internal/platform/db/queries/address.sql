-- name: GetAllProvinces :many
SELECT
  code::TEXT AS code,
  name::TEXT AS name,
  name_en::TEXT AS name_en,
  full_name::TEXT AS full_name,
  code_name::TEXT AS code_name
FROM
  provinces
ORDER BY
  code ASC;

-- name: GetDistrictsByProvinceCode :many
SELECT
  code::TEXT AS code,
  province_code::TEXT AS province_code,
  name::TEXT AS name,
  name_en::TEXT AS name_en,
  full_name::TEXT AS full_name,
  code_name::TEXT AS code_name
FROM
  districts
WHERE
  province_code = sqlc.arg ('province_code')
ORDER BY
  code ASC;

-- name: GetWardsByDistrictCode :many
SELECT
  code::TEXT AS code,
  district_code::TEXT AS district_code,
  name::TEXT AS name,
  name_en::TEXT AS name_en,
  full_name::TEXT AS full_name,
  code_name::TEXT AS code_name
FROM
  wards
WHERE
  district_code = sqlc.arg ('district_code')
ORDER BY
  code ASC;

-- name: GetProviderLocationCode :one
SELECT
  plm.provider_location_code
FROM
  provider_location_mappings plm
  JOIN shipping_providers sp ON sp.id = plm.provider_id
WHERE
  sp.code = sqlc.arg ('shipping_provider_code')
  AND sp.is_active = TRUE
  AND plm.level = sqlc.arg ('level')
  AND plm.internal_code = sqlc.arg ('internal_code');

-- name: ListAddressesByUserId :many
SELECT
  id AS address_id,
  user_id,
  label,
  name,
  phone,
  province_code,
  district_code,
  ward_code,
  detail,
  is_default_shipping,
  is_default_billing,
  created_at,
  updated_at
FROM
  addresses
WHERE
  user_id = sqlc.arg ('user_id')
ORDER BY
  is_default_shipping DESC,
  is_default_billing DESC,
  updated_at DESC,
  created_at DESC;

-- name: GetAddressByIdAndUserId :one
SELECT
  id AS address_id,
  user_id,
  label,
  name,
  phone,
  province_code,
  district_code,
  ward_code,
  detail,
  is_default_shipping,
  is_default_billing,
  created_at,
  updated_at
FROM
  addresses
WHERE
  id = sqlc.arg ('address_id')
  AND user_id = sqlc.arg ('user_id');

-- name: ClearDefaultShippingAddress :exec
UPDATE addresses
SET
  is_default_shipping = FALSE
WHERE
  user_id = sqlc.arg ('user_id')
  AND is_default_shipping = TRUE;

-- name: ClearDefaultBillingAddress :exec
UPDATE addresses
SET
  is_default_billing = FALSE
WHERE
  user_id = sqlc.arg ('user_id')
  AND is_default_billing = TRUE;

-- name: CreateAddress :one
INSERT INTO
  addresses (
    user_id,
    label,
    name,
    phone,
    province_code,
    district_code,
    ward_code,
    detail,
    is_default_shipping,
    is_default_billing
  )
VALUES
  ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING
  id AS address_id,
  user_id,
  label,
  name,
  phone,
  province_code,
  district_code,
  ward_code,
  detail,
  is_default_shipping,
  is_default_billing,
  created_at,
  updated_at;

-- name: UpdateAddress :one
UPDATE addresses
SET
  label = COALESCE(sqlc.narg ('label')::TEXT, label),
  name = COALESCE(sqlc.narg ('name')::TEXT, name),
  phone = COALESCE(sqlc.narg ('phone')::TEXT, phone),
  province_code = COALESCE(sqlc.narg ('province_code')::TEXT, province_code),
  district_code = COALESCE(sqlc.narg ('district_code')::TEXT, district_code),
  ward_code = COALESCE(sqlc.narg ('ward_code')::TEXT, ward_code),
  detail = COALESCE(sqlc.narg ('detail')::TEXT, detail),
  is_default_shipping = COALESCE(
    sqlc.narg ('is_default_shipping')::BOOLEAN,
    is_default_shipping
  ),
  is_default_billing = COALESCE(
    sqlc.narg ('is_default_billing')::BOOLEAN,
    is_default_billing
  )
WHERE
  id = sqlc.arg ('address_id')
  AND user_id = sqlc.arg ('user_id')
RETURNING
  id AS address_id,
  user_id,
  label,
  name,
  phone,
  province_code,
  district_code,
  ward_code,
  detail,
  is_default_shipping,
  is_default_billing,
  created_at,
  updated_at;

-- name: DeleteAddress :execrows
DELETE FROM addresses
WHERE
  id = sqlc.arg ('address_id')
  AND user_id = sqlc.arg ('user_id');
