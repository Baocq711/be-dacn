-- Drop tables (CASCADE will drop related indexes, triggers, constraints)
DROP TABLE IF EXISTS notification_settings CASCADE;

DROP TABLE IF EXISTS point_transactions CASCADE;

DROP TABLE IF EXISTS wishlists CASCADE;

DROP TABLE IF EXISTS email_otp CASCADE;

DROP TABLE IF EXISTS refresh_tokens CASCADE;

DROP TABLE IF EXISTS auth CASCADE;

DROP TABLE IF EXISTS users CASCADE;

DROP TABLE IF EXISTS role_permissions CASCADE;

DROP TABLE IF EXISTS permissions CASCADE;

DROP TABLE IF EXISTS roles CASCADE;

-- Drop functions
DROP FUNCTION IF EXISTS update_modified_column;

-- Drop types
DROP TYPE IF EXISTS otp_type;

DROP TYPE IF EXISTS point_transaction_type;

DROP TYPE IF EXISTS auth_provider;
