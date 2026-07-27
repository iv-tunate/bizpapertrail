-- name: CreateUser :one
INSERT INTO users(name, email, password, phone_number, business_name, is_admin)
VALUES($1, $2, $3, $4, $5, $6)
RETURNING id, email, name, phone_number, business_name, is_admin, premium, allow_delete_invoice_receipt, created_at, updated_at, verified, blacklisted;

-- name: VerifyUserEmail :one
UPDATE users 
SET verified = TRUE
WHERE email = $1
RETURNING id, email, name, phone_number, business_name, is_admin, premium, allow_delete_invoice_receipt, created_at, updated_at, verified, blacklisted;

-- name: CheckUserExistsViaEmail :one
SELECT EXISTS(
    SELECT 1 FROM users WHERE email = $1
);

-- name: ChangePassword :exec
UPDATE users
SET password = $1
WHERE email = $2;

-- name: GetUserDetails :one
SELECT id, email, name, phone_number, logo_url, business_name, is_admin, premium, allow_delete_invoice_receipt, created_at, updated_at, verified, blacklisted
FROM users WHERE id = $1;

-- name: GetUserEmail :one
SELECT email from users WHERE id = $1;

-- name: GetBusinessName :one
SELECT business_name FROM users WHERE id = $1;

-- name: GetUserDetailsViaEmail :one
SELECT id, email, name, phone_number, business_name, is_admin, premium, allow_delete_invoice_receipt, created_at, updated_at, verified, blacklisted
FROM users WHERE email = $1;

-- name: GetUserLoginDetails :one
SELECT id, email, name, password, last_login_device, is_admin, verified, blacklisted, premium, business_name
FROM users WHERE email = $1;

-- name: UpdateLastLoginDevice :exec
UPDATE users
SET last_login_device = $2,
    last_login_at = NOW()
WHERE email = $1;

-- name: UpdateUserPremiumStatus :exec
UPDATE users
SET premium = $2 WHERE id = $1;

-- name: UpdateUserPremiumStatusViaEmail :one
UPDATE users
SET premium = $2 WHERE email = $1
RETURNING id;

-- name: UpdateAllowDeleteStatus :exec
UPDATE users
SET allow_delete_invoice_receipt = $2 WHERE id = $1;

-- name: GetAllUsers :many
SELECT id, email, name, phone_number, business_name, is_admin, premium, allow_delete_invoice_receipt, created_at, updated_at, verified, blacklisted
FROM users
ORDER BY created_at DESC;

-- name: BlacklistUser :one
UPDATE users
SET blacklisted = TRUE, updated_at = NOW()
WHERE id = $1
RETURNING id, email, name, phone_number, business_name, is_admin, premium, allow_delete_invoice_receipt, created_at, updated_at, verified, blacklisted;

-- name: UnblacklistUser :one
UPDATE users
SET blacklisted = FALSE, updated_at = NOW()
WHERE id = $1
RETURNING id, email, name, phone_number, business_name, is_admin, premium, allow_delete_invoice_receipt, created_at, updated_at, verified, blacklisted;

-- name: SetAdminStatus :one
UPDATE users
SET is_admin = $2, updated_at = NOW()
WHERE id = $1
RETURNING id, email, name, phone_number, logo_url, business_name, is_admin, premium, allow_delete_invoice_receipt, created_at, updated_at, verified, blacklisted;

-- name: UpdateUser :one
UPDATE users
SET 
  name = COALESCE(NULLIF(sqlc.narg('name')::text, ''), name),
  business_name = COALESCE(NULLIF(sqlc.narg('business_name')::text, ''), business_name),
  phone_number = COALESCE(NULLIF(sqlc.narg('phone_number')::text, ''), phone_number),
  allow_delete_invoice_receipt = COALESCE(sqlc.narg('allow_delete_invoice_receipt')::boolean, allow_delete_invoice_receipt),
  updated_at = NOW()
WHERE id = $1
RETURNING id, email, name, phone_number, logo_url, business_name, is_admin, premium, allow_delete_invoice_receipt, created_at, updated_at, verified, blacklisted;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;

-- name: AddLogoUrl :one
UPDATE users
SET logo_url = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING logo_url;

-- name: GetLogoUrl :one
SELECT logo_url FROM users WHERE id = $1;

-- name: RemoveLogoUrl :exec
UPDATE users
SET logo_url = 'none',
    updated_at = NOW()
WHERE id = $1;

-- name: CheckPremiumStatus :one
SELECT premium, business_name FROM users WHERE id = $1;
