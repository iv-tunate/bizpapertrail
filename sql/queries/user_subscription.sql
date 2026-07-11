-- name: CreateUserSubscription :exec
INSERT INTO user_subscriptions(user_id, plan_id, provider_sub_id, plan_name, provider,
status, period_end, period_start)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (provider_sub_id)
DO UPDATE 
SET
    period_end = EXCLUDED.period_end, 
    period_start = EXCLUDED.period_start,
    status = EXCLUDED.status,
    updated_at = NOW();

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
    WHERE period_end <= NOW() AND status NOT IN ('expired', 'cancelled')
    RETURNING user_id
)

-- name: ExpireUsersPremium :exec
UPDATE users SET premium = false
WHERE id IN (
    SELECT user_id FROM expired_subs
);