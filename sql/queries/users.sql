-- name: CreateUser :one
INSERT INTO users(name, email, password, phone_number, is_admin)
VALUES($1, $2, $3, $4, $5)
RETURNING id, email, name, phone_number, is_admin, premium, allow_delete_invoice_receipt, created_at, updated_at, verified, blacklisted;

-- name: VerifyUserEmail :one
UPDATE users 
SET verified = TRUE
WHERE email = $1
RETURNING id, email, name, phone_number, is_admin, premium, allow_delete_invoice_receipt, created_at, updated_at, verified, blacklisted;

-- name: CheckUserExistsViaEmail :one
SELECT EXISTS(
    SELECT 1 FROM users WHERE email = $1
);

-- name: CheckUserExistsViaEmail2 :one
SELECT 
    name, 
    TRUE AS exists
FROM users 
WHERE email = $1;

SELECT name FROM users WHERE email = $1;

-- name: ChangePassword :exec
UPDATE users
SET password = $1
WHERE email = $2;

-- name: GetUserDetails :one
SELECT 
    u.id, u.name, u.email, u.phone_number, u.created_at, u.updated_at, u.is_admin, u.verified,
    u.blacklisted, u.allow_delete_invoice_receipt, u.last_login_at,
    EXISTS (
        SELECT 1 FROM user_subscriptions us
        WHERE us.user_id = u.id AND us.status = 'active' AND us.period_end > NOW()
    ) AS premium,
    (
        SELECT us.period_end FROM user_subscriptions us
        WHERE us.user_id = u.id AND us.provider = 'TRIAL' AND us.status = 'active' AND us.period_end > NOW()
          AND NOT EXISTS (
              SELECT 1 FROM user_subscriptions p
              WHERE p.user_id = u.id AND p.status = 'active' AND p.period_end > NOW() AND p.provider <> 'TRIAL'
          )
        LIMIT 1
    ) AS trial_ends_at,
    CASE
        WHEN EXISTS (
            SELECT 1 FROM user_subscriptions us
            WHERE us.user_id = u.id AND us.provider = 'TRIAL' AND us.status = 'active' AND us.period_end > NOW()
        ) AND NOT EXISTS (
            SELECT 1 FROM user_subscriptions p
            WHERE p.user_id = u.id AND p.status = 'active' AND p.period_end > NOW() AND p.provider <> 'TRIAL'
        ) THEN 'active'
        WHEN EXISTS (
            SELECT 1 FROM user_subscriptions us
            WHERE us.user_id = u.id AND us.provider = 'TRIAL' AND us.period_end <= NOW()
        ) AND NOT EXISTS (
            SELECT 1 FROM user_subscriptions p
            WHERE p.user_id = u.id AND p.status = 'active' AND p.period_end > NOW()
        ) THEN 'ended'
        ELSE ''
    END::text AS trial_status,
    b.business_name,
    b.id AS business_id,
    EXISTS (
        SELECT 1 FROM user_subscriptions us 
        WHERE us.user_id = u.id 
          AND us.status = 'active' 
          AND us.period_end > NOW()
    ) AS has_active_subscription,
    (
        SELECT MAX(us.period_end)::timestamptz FROM user_subscriptions us
        WHERE us.user_id = u.id AND us.status = 'active' AND us.period_end > NOW()
    ) AS plan_ends_at,
    COALESCE((
        SELECT us.sub_type FROM user_subscriptions us
        WHERE us.user_id = u.id AND us.status = 'active' AND us.period_end > NOW()
        ORDER BY (us.sub_type = 'premium-pro') DESC
        LIMIT 1
    ), '')::text AS plan_type
FROM users u
INNER JOIN business_account b
    ON u.id = b.user_id
WHERE u.id = $1
ORDER BY b.created_at ASC, b.id ASC
LIMIT 1;

-- name: GetUserEmail :one
SELECT email from users WHERE id = $1;

-- name: GetUserDetailsViaEmail :one
SELECT id, email, name, phone_number, is_admin, premium, allow_delete_invoice_receipt, created_at, updated_at, verified, blacklisted
FROM users WHERE email = $1;

-- name: GetUserIDByEmail :one
SELECT id FROM users WHERE LOWER(email) = LOWER($1);

-- name: GetUserLoginDetails :one
SELECT id, email, name, password, last_login_device, is_admin, verified, blacklisted, premium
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
SELECT u.*, b.business_name, b.id as business_id
FROM users u
INNER JOIN business_account b ON u.id = b.user_id
ORDER BY u.created_at DESC;

-- name: BlacklistUser :one
UPDATE users
SET blacklisted = TRUE, updated_at = NOW()
WHERE id = $1
RETURNING id, email, name, phone_number, is_admin, premium, allow_delete_invoice_receipt, created_at, updated_at, verified, blacklisted;

-- name: UnblacklistUser :one
UPDATE users
SET blacklisted = FALSE, updated_at = NOW()
WHERE id = $1
RETURNING id, email, name, phone_number, is_admin, premium, allow_delete_invoice_receipt, created_at, updated_at, verified, blacklisted;

-- name: SetAdminStatus :one
UPDATE users
SET is_admin = $2, updated_at = NOW()
WHERE id = $1
RETURNING id, email, name, phone_number, is_admin, premium, allow_delete_invoice_receipt, created_at, updated_at, verified, blacklisted;

-- name: UpdateUser :one
UPDATE users
SET 
  name = COALESCE(NULLIF(sqlc.narg('name')::text, ''), name),
  phone_number = COALESCE(NULLIF(sqlc.narg('phone_number')::text, ''), phone_number),
  allow_delete_invoice_receipt = COALESCE(sqlc.narg('allow_delete_invoice_receipt')::boolean, allow_delete_invoice_receipt),
  updated_at = NOW()
WHERE id = $1
RETURNING id, email, name, phone_number, is_admin, premium, allow_delete_invoice_receipt, created_at, updated_at, verified, blacklisted;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;

-- name: RecomputeUserPremium :exec
UPDATE users
SET premium = EXISTS (
    SELECT 1 FROM user_subscriptions us
    WHERE us.user_id = $1 AND us.status = 'active' AND us.period_end > NOW()
)
WHERE users.id = $1;

-- name: CheckPremiumStatus :one
SELECT EXISTS (
    SELECT 1 FROM user_subscriptions us
    WHERE us.user_id = $1 AND us.status = 'active' AND us.period_end > NOW()
) AS premium;
