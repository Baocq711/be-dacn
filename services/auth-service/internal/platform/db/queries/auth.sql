-- name: CreateAuth :one
INSERT INTO
  auth (user_id, password_hash, provider)
VALUES
  ($1, $2, $3)
RETURNING
  id AS auth_id;

-- name: CreateAuthForExistingUser :one
INSERT INTO
  auth (
    user_id,
    provider,
    provider_id,
    provider_refresh_token
  )
VALUES
  ($1, $2, $3, $4)
RETURNING
  id AS auth_id;

-- name: GetAuthByProviderId :one
SELECT
  a.id AS auth_id,
  u.id AS user_id,
  u.email,
  u.role_id
FROM
  users u
  JOIN auth a ON u.id = a.user_id
WHERE
  a.provider = $1
  AND a.provider_id = $2
  AND u.deleted_at IS NULL
  AND a.deleted_at IS NULL;

-- name: GetUserIdByEmail :one
SELECT
  id AS user_id,
  role_id
FROM
  users
WHERE
  email = $1
  AND deleted_at IS NULL;

-- name: UpdateProviderRefreshTokenById :exec
UPDATE auth
SET
  provider_refresh_token = $1,
  updated_at = NOW()
WHERE
  id = sqlc.arg (auth_id);

-- name: GetAuthByEmail :one
SELECT
  a.id AS auth_id,
  u.id AS user_id,
  u.email,
  a.password_hash,
  a.provider,
  u.role_id
FROM
  users u
  JOIN auth a ON u.id = a.user_id
WHERE
  u.email = $1
  AND a.provider = $2
  AND u.deleted_at IS NULL
  AND a.deleted_at IS NULL;

-- name: GetAuthById :one
SELECT
  a.id AS auth_id,
  a.user_id
FROM
  auth a
WHERE
  a.id = $1
  AND a.deleted_at IS NULL;

-- name: GetPasswordHashByUserId :one
SELECT
  a.id AS auth_id,
  a.password_hash
FROM
  auth a
  JOIN users u ON u.id = a.user_id
WHERE
  a.user_id = $1
  AND a.provider = 'local'
  AND a.deleted_at IS NULL
  AND u.deleted_at IS NULL;

-- name: UpdatePasswordHash :exec
UPDATE auth
SET
  password_hash = $1
WHERE
  id = sqlc.arg (auth_id);

-- name: CreateOtp :exec
INSERT INTO
  email_otp (email, otp, type, expires_at, created_at)
VALUES
  ($1, $2, $3, $4, NOW())
ON CONFLICT (email, type) DO UPDATE
SET
  otp = EXCLUDED.otp,
  type = EXCLUDED.type,
  expires_at = EXCLUDED.expires_at,
  created_at = NOW();

-- name: GetOtpByEmailAndType :one
SELECT
  id AS otp_id,
  otp,
  expires_at
FROM
  email_otp
WHERE
  email = $1
  AND type = $2;

-- name: UpdateFailedAttemptsOtpById :execrows
UPDATE email_otp
SET
  failed_attempts = failed_attempts + 1
WHERE
  id = sqlc.arg (otp_id);

-- name: DeleteOtpByEmailAndType :execrows
DELETE FROM email_otp
WHERE
  email = $1
  AND type = $2;

-- name: DeleteOtpById :execrows
DELETE FROM email_otp
WHERE
  id = sqlc.arg (otp_id);

-- name: DeleteExpiredOtps :exec
DELETE FROM email_otp
WHERE
  expires_at < NOW();

-- name: CreateRefreshToken :one
INSERT INTO
  refresh_tokens (auth_id, expires_at)
VALUES
  ($1, $2)
ON CONFLICT (auth_id) DO UPDATE
SET
  id = DEFAULT,
  expires_at = EXCLUDED.expires_at,
  updated_at = NOW()
RETURNING
  id AS refresh_token_id,
  expires_at;

-- name: FindRefreshTokenById :one
SELECT
  r.id AS refresh_token_id,
  a.user_id
FROM
  refresh_tokens r
  JOIN auth a ON r.auth_id = a.id
WHERE
  r.id = $1
  AND r.expires_at > NOW();

-- name: DeleteRefreshTokenById :one
WITH
  deleted_token AS (
    DELETE FROM refresh_tokens rt
    WHERE
      rt.id = sqlc.arg (refresh_token_id)
    RETURNING
      auth_id
  )
SELECT
  a.user_id,
  a.id AS auth_id,
  u.role_id
FROM
  auth a
  JOIN users u ON a.user_id = u.id,
  deleted_token dt
WHERE
  a.id = dt.auth_id;

-- name: DeleteAllByAuthId :execrows
DELETE FROM refresh_tokens
WHERE
  auth_id = sqlc.arg (auth_id);

-- name: DeleteExpiredRefreshTokens :execrows
DELETE FROM refresh_tokens
WHERE
  expires_at <= NOW();
