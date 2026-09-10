-- name: CreateUserSubscription :one
INSERT INTO user_subscriptions(user_id, plan_id, provider_sub_id, plan_name, provider,
status, period_end, period_start)
VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
ON CONFLICT (provider_sub_id)
DO UPDATE 
SET
    period_end = COALESCE(EXCLUDED.period_end, user_subscriptions.period_end),
    status = COALESCE(EXCLUDED.status, user_subscriptions.status),
    period_start = 
    CASE
        WHEN EXCLUDED.period_end > user_subscriptions.period_end THEN NOW()
        ELSE user_subscriptions.period_start
    END,
    updated_at = NOW()
RETURNING *;

-- name: GetActiveUserSubscription :one
SELECT * FROM user_subscriptions 
WHERE user_id = $1 AND status = 'active' AND period_end > NOW();

-- name: GetUserSubscription :one
SELECT * FROM user_subscriptions
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT 1;

-- name: ExpireUserSubscriptions :exec
WITH expired_subs AS(
    UPDATE user_subscriptions
    SET status = 'expired', updated_at = NOW()
    WHERE period_end <= NOW() AND status NOT IN ('expired', 'cancelled', 'inactive')
    RETURNING user_id
)
UPDATE users SET premium = false
WHERE id IN (
    SELECT user_id FROM expired_subs
);

-- name: DisableUserSubscription :exec
UPDATE user_subscriptions
SET status = 'cancelled', updated_at = NOW()
WHERE provider_sub_id = $1;

-- name: CheckPremiumType :one
SELECT sub_type FROM user_subscriptions WHERE user_id = $1 AND status = 'active' AND period_end > NOW();


-- name: HasActiveSubscription :one
SELECT EXISTS (
    SELECT 1
    FROM user_subscriptions
    WHERE user_id = $1
      AND status = 'active'
      AND period_end > NOW()
) AS has_active_subscription;