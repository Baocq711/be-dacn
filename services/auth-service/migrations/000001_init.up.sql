-- ===================== TYPES =====================
CREATE TYPE auth_provider AS ENUM('LOCAL', 'GOOGLE');

CREATE TYPE otp_type AS ENUM('SIGN_UP', 'CHANGE_PASSWORD', 'RESET_PASSWORD');

CREATE TYPE point_transaction_type AS ENUM('EARN', 'REDEEM', 'EXPIRE', 'ADJUST');

CREATE TYPE gender AS ENUM('male', 'female', 'other');

-- ===================== FUNCTIONS =====================
CREATE OR REPLACE FUNCTION update_modified_column () RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- ===================== ROLES =====================
CREATE TABLE IF NOT EXISTS roles (
  id UUID DEFAULT uuidv7 (),
  code TEXT NOT NULL,
  name TEXT NOT NULL,
  description TEXT,
  is_system BOOLEAN NOT NULL DEFAULT FALSE,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_by UUID,
  updated_by UUID,
  deleted_by UUID,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ,
  CONSTRAINT pk_roles PRIMARY KEY (id),
  CONSTRAINT uq_roles_code UNIQUE (code)
);

CREATE INDEX idx_roles_code ON roles (code);

CREATE INDEX idx_roles_is_active ON roles (is_active);

CREATE INDEX idx_roles_deleted_at ON roles (deleted_at);

CREATE TRIGGER update_roles_modtime BEFORE
UPDATE ON roles FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();

-- ===================== PERMISSIONS =====================
CREATE TABLE IF NOT EXISTS permissions (
  id UUID DEFAULT uuidv7 (),
  code TEXT GENERATED ALWAYS AS (resource::TEXT || ':' || action::TEXT) STORED,
  resource TEXT NOT NULL,
  action TEXT NOT NULL,
  name TEXT NOT NULL,
  description TEXT,
  is_system BOOLEAN NOT NULL DEFAULT FALSE,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_by UUID,
  updated_by UUID,
  deleted_by UUID,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ,
  CONSTRAINT pk_permissions PRIMARY KEY (id),
  CONSTRAINT uq_permissions_code UNIQUE (code),
  CONSTRAINT uq_permissions_resource_action UNIQUE (resource, action)
);

CREATE INDEX idx_permissions_resource ON permissions (resource);

CREATE INDEX idx_permissions_action ON permissions (action);

CREATE INDEX idx_permissions_is_active ON permissions (is_active);

CREATE INDEX idx_permissions_deleted_at ON permissions (deleted_at);

CREATE TRIGGER update_permissions_modtime BEFORE
UPDATE ON permissions FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();

-- ===================== ROLE_PERMISSIONS =====================
CREATE TABLE IF NOT EXISTS role_permissions (
  role_id UUID NOT NULL,
  permission_id UUID NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT pk_role_permissions PRIMARY KEY (role_id, permission_id),
  CONSTRAINT fk_role_permissions_role_id FOREIGN KEY (role_id) REFERENCES roles (id) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT fk_role_permissions_permission_id FOREIGN KEY (permission_id) REFERENCES permissions (id) ON DELETE CASCADE ON UPDATE CASCADE
);

CREATE INDEX idx_role_permissions_permission_id ON role_permissions (permission_id);

-- ===================== USERS =====================
CREATE TABLE IF NOT EXISTS users (
  id UUID DEFAULT uuidv7 (),
  email TEXT NOT NULL,
  name TEXT,
  phone TEXT,
  avatar TEXT,
  date_of_birth DATE,
  gender gender,
  loyalty_points BIGINT NOT NULL DEFAULT 0,
  email_verified BOOLEAN NOT NULL DEFAULT FALSE,
  phone_verified BOOLEAN NOT NULL DEFAULT FALSE,
  role_id UUID NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ,
  CONSTRAINT pk_users PRIMARY KEY (id),
  CONSTRAINT uq_users_email UNIQUE (email),
  CONSTRAINT fk_users_role_id FOREIGN KEY (role_id) REFERENCES roles (id) ON DELETE RESTRICT ON UPDATE CASCADE
);

CREATE INDEX idx_users_email ON users (email);

CREATE INDEX idx_users_deleted_at ON users (deleted_at);

CREATE INDEX idx_users_role_id ON users (role_id);

CREATE TRIGGER update_users_modtime BEFORE
UPDATE ON users FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();

-- ===================== AUTH =====================
CREATE TABLE IF NOT EXISTS auth (
  id UUID DEFAULT uuidv7 (),
  user_id UUID NOT NULL,
  password_hash TEXT,
  provider auth_provider NOT NULL DEFAULT 'LOCAL',
  provider_id TEXT,
  provider_refresh_token TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ,
  CONSTRAINT pk_auth PRIMARY KEY (id),
  CONSTRAINT fk_auth_user_id FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT uq_auth_user_id_provider UNIQUE (user_id, provider),
  CONSTRAINT uq_auth_provider_provider_id UNIQUE (provider, provider_id)
);

CREATE INDEX idx_auth_user_id ON auth (user_id);

CREATE INDEX idx_auth_deleted_at ON auth (deleted_at);

CREATE INDEX idx_auth_provider_provider_id ON auth (provider, provider_id);

CREATE TRIGGER update_auth_modtime BEFORE
UPDATE ON auth FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();

-- ===================== REFRESH_TOKENS =====================
CREATE TABLE IF NOT EXISTS refresh_tokens (
  id UUID DEFAULT uuidv7 (),
  auth_id UUID NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT pk_refresh_tokens PRIMARY KEY (id),
  CONSTRAINT uq_refresh_tokens_auth_id UNIQUE (auth_id),
  CONSTRAINT fk_refresh_tokens_auth_id FOREIGN KEY (auth_id) REFERENCES auth (id) ON DELETE CASCADE ON UPDATE CASCADE
);

CREATE INDEX idx_refresh_tokens_auth_id ON refresh_tokens (auth_id);

CREATE INDEX idx_refresh_tokens_expires_at ON refresh_tokens (expires_at);

CREATE TRIGGER update_refresh_tokens_modtime BEFORE
UPDATE ON refresh_tokens FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();

-- ===================== EMAIL_OTP =====================
CREATE TABLE IF NOT EXISTS email_otp (
  id UUID DEFAULT uuidv7 (),
  email TEXT NOT NULL,
  otp TEXT NOT NULL,
  type otp_type NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  failed_attempts INT NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT pk_email_otp PRIMARY KEY (id),
  CONSTRAINT uq_email_otp_email_type UNIQUE (email, type)
);

CREATE INDEX idx_email_otp_email_otp ON email_otp (email, otp);

-- ===================== WISHLISTS =====================
CREATE TABLE IF NOT EXISTS wishlists (
  id UUID DEFAULT uuidv7 (),
  user_id UUID NOT NULL,
  product_id UUID NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT pk_wishlists PRIMARY KEY (id),
  CONSTRAINT uq_wishlists_user_id_product_id UNIQUE (user_id, product_id),
  CONSTRAINT fk_wishlists_user_id FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE ON UPDATE CASCADE
);

CREATE INDEX idx_wishlists_user_id ON wishlists (user_id);

-- ===================== NOTIFICATION_SETTINGS =====================
CREATE TABLE IF NOT EXISTS notification_settings (
  id UUID DEFAULT uuidv7 (),
  user_id UUID NOT NULL,
  email_orders BOOLEAN NOT NULL DEFAULT TRUE,
  email_promotions BOOLEAN NOT NULL DEFAULT FALSE,
  email_security BOOLEAN NOT NULL DEFAULT TRUE,
  email_feedback BOOLEAN NOT NULL DEFAULT FALSE,
  sms_orders BOOLEAN NOT NULL DEFAULT TRUE,
  sms_promotions BOOLEAN NOT NULL DEFAULT FALSE,
  sms_security BOOLEAN NOT NULL DEFAULT TRUE,
  sms_feedback BOOLEAN NOT NULL DEFAULT FALSE,
  push_enabled BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT pk_notification_settings PRIMARY KEY (id),
  CONSTRAINT uq_notification_settings_user_id UNIQUE (user_id),
  CONSTRAINT fk_notification_settings_user_id FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE ON UPDATE CASCADE
);

CREATE INDEX idx_notification_settings_user_id ON notification_settings (user_id);

CREATE TRIGGER update_notification_settings_modtime BEFORE
UPDATE ON notification_settings FOR EACH ROW
EXECUTE FUNCTION update_modified_column ();

-- ===================== POINT_TRANSACTIONS =====================
CREATE TABLE IF NOT EXISTS point_transactions (
  id UUID DEFAULT uuidv7 (),
  user_id UUID NOT NULL,
  type point_transaction_type NOT NULL,
  points BIGINT NOT NULL,
  balance_after BIGINT NOT NULL,
  reference_type TEXT,
  reference_id UUID,
  description TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT pk_point_transactions PRIMARY KEY (id),
  CONSTRAINT fk_point_transactions_user_id FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE ON UPDATE CASCADE
);

CREATE INDEX idx_point_transactions_user ON point_transactions (user_id);

CREATE INDEX idx_point_transactions_ref ON point_transactions (reference_type, reference_id);
