CREATE OR REPLACE FUNCTION update_modified_column () RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE IF NOT EXISTS provinces (
  code TEXT NOT NULL,
  name TEXT NOT NULL,
  name_en TEXT NOT NULL DEFAULT '',
  full_name TEXT NOT NULL DEFAULT '',
  code_name TEXT NOT NULL DEFAULT '',
  CONSTRAINT pk_provinces PRIMARY KEY (code)
);

CREATE TABLE IF NOT EXISTS districts (
  code TEXT NOT NULL,
  province_code TEXT NOT NULL,
  name TEXT NOT NULL,
  name_en TEXT NOT NULL DEFAULT '',
  full_name TEXT NOT NULL DEFAULT '',
  code_name TEXT NOT NULL DEFAULT '',
  CONSTRAINT pk_districts PRIMARY KEY (code),
  CONSTRAINT fk_districts__provinces__province_code FOREIGN KEY (province_code) REFERENCES provinces (code) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT uq_districts__province_code_code UNIQUE (province_code, code)
);

CREATE TABLE IF NOT EXISTS wards (
  code TEXT NOT NULL,
  district_code TEXT NOT NULL,
  name TEXT NOT NULL,
  name_en TEXT NOT NULL DEFAULT '',
  full_name TEXT NOT NULL DEFAULT '',
  code_name TEXT NOT NULL DEFAULT '',
  CONSTRAINT pk_wards PRIMARY KEY (code),
  CONSTRAINT fk_wards__districts__district_code FOREIGN KEY (district_code) REFERENCES districts (code) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT uq_wards__district_code_code UNIQUE (district_code, code)
);

CREATE TABLE IF NOT EXISTS shipping_providers (
  id UUID NOT NULL DEFAULT GEN_RANDOM_UUID(),
  code TEXT NOT NULL,
  name TEXT NOT NULL,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT pk_shipping_providers PRIMARY KEY (id),
  CONSTRAINT uq_shipping_providers__code UNIQUE (code)
);

CREATE TABLE IF NOT EXISTS provider_location_mappings (
  id UUID NOT NULL DEFAULT GEN_RANDOM_UUID(),
  provider_id UUID NOT NULL,
  level TEXT NOT NULL,
  internal_code TEXT NOT NULL,
  provider_location_code TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT pk_provider_location_mappings PRIMARY KEY (id),
  CONSTRAINT fk_provider_location_mappings__shipping_providers__provider_id FOREIGN KEY (provider_id) REFERENCES shipping_providers (id) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT chk_provider_location_mappings__level CHECK (level IN ('province', 'district', 'ward')),
  CONSTRAINT uq_provider_location_mappings__provider_id_level_internal_code UNIQUE (provider_id, level, internal_code)
);

CREATE TABLE IF NOT EXISTS addresses (
  id UUID NOT NULL DEFAULT UUIDV7(),
  user_id UUID NOT NULL,
  label TEXT,
  name TEXT NOT NULL,
  phone TEXT NOT NULL,
  province_code TEXT NOT NULL,
  district_code TEXT NOT NULL,
  ward_code TEXT NOT NULL,
  detail TEXT NOT NULL,
  is_default_shipping BOOLEAN NOT NULL DEFAULT FALSE,
  is_default_billing BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT pk_addresses PRIMARY KEY (id),
  CONSTRAINT fk_addresses__districts__province_code_district_code FOREIGN KEY (province_code, district_code) REFERENCES districts (province_code, code) ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT fk_addresses__wards__district_code_ward_code FOREIGN KEY (district_code, ward_code) REFERENCES wards (district_code, code) ON DELETE RESTRICT ON UPDATE CASCADE
);

CREATE INDEX idx_districts__province_code ON districts (province_code);

CREATE INDEX idx_wards__district_code ON wards (district_code);

CREATE INDEX idx_provider_location_mappings__provider_id_level_internal_code ON provider_location_mappings (provider_id, level, internal_code);

CREATE INDEX idx_addresses__user_id ON addresses (user_id);

CREATE UNIQUE INDEX uidx_addresses__user_id_default_shipping ON addresses (user_id)
WHERE
  is_default_shipping = TRUE;

CREATE UNIQUE INDEX uidx_addresses__user_id_default_billing ON addresses (user_id)
WHERE
  is_default_billing = TRUE;

CREATE TRIGGER trg_shipping_providers__set_updated_at
BEFORE UPDATE ON shipping_providers FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();

CREATE TRIGGER trg_addresses__set_updated_at
BEFORE UPDATE ON addresses FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();

INSERT INTO
  shipping_providers (code, name, is_active)
VALUES
  ('GHN', 'Giao Hàng Nhanh', TRUE)
ON CONFLICT (code) DO UPDATE
SET
  name = EXCLUDED.name,
  is_active = EXCLUDED.is_active,
  updated_at = NOW();
