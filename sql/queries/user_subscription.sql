-- name: CreateUserSubscription :one
INSERT INTO user_subscriptions(user_id, plan_id, provider_sub_id, plan_name, provider,
status, period_end, period_start, sub_type)
VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), $8)
ON CONFLICT (provider_sub_id)
DO UPDATE 
SET
    sub_type = EXCLUDED.sub_type,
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
WHERE user_id = $1 AND status = 'active' AND period_end > NOW()
ORDER BY (sub_type = 'premium-pro') DESC, period_end DESC
LIMIT 1;

-- name: GetLatestPaystackSubscription :one
SELECT * FROM user_subscriptions
WHERE user_id = $1 AND provider = 'PAYSTACK'
ORDER BY created_at DESC
LIMIT 1;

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
UPDATE users u SET premium = EXISTS (
    SELECT 1 FROM user_subscriptions us
    WHERE us.user_id = u.id AND us.status = 'active' AND us.period_end > NOW()
)
WHERE u.id IN (
    SELECT user_id FROM expired_subs
);

-- name: DisableUserSubscription :exec
UPDATE user_subscriptions
SET auto_renew = FALSE,
    status = CASE WHEN period_end <= NOW() THEN 'cancelled' ELSE status END,
    updated_at = NOW()
WHERE provider_sub_id = $1;

-- name: CheckPremiumType :one
SELECT sub_type FROM user_subscriptions
WHERE user_id = $1 AND status = 'active' AND period_end > NOW()
ORDER BY (sub_type = 'premium-pro') DESC
LIMIT 1;

-- name: SupersedePremiumSubscriptions :many
UPDATE user_subscriptions
SET status = 'cancelled', updated_at = NOW()
WHERE user_id = $1 AND sub_type = 'premium' AND status = 'active' AND provider_sub_id <> $2
RETURNING provider_sub_id, provider;

-- name: GetSubscriptionByProviderID :one
SELECT * FROM user_subscriptions WHERE provider_sub_id = $1;

-- name: UpdateSubscriptionFromProvider :one
UPDATE user_subscriptions
SET period_end = $2,
    status = COALESCE(NULLIF($3::text, ''), status),
    updated_at = NOW()
WHERE provider_sub_id = $1
RETURNING user_id;

-- name: HasActiveSubscription :one
SELECT EXISTS (
    SELECT 1
    FROM user_subscriptions
    WHERE user_id = $1
      AND status = 'active'
      AND period_end > NOW()
) AS has_active_subscription;

-- name: ClaimTrial :one
INSERT INTO trial_claims (email, user_id) VALUES ($1, $2)
ON CONFLICT (email) DO NOTHING
RETURNING email;

-- name: CreateTrialSubscription :exec
INSERT INTO user_subscriptions (user_id, plan_name, provider_sub_id, provider, status, period_start, period_end, sub_type)
SELECT u.id, '3-Day Free Trial', 'trial_' || u.id::text, 'TRIAL', 'active', NOW(), NOW() + INTERVAL '3 days', 'premium'
FROM users u WHERE u.id = $1
ON CONFLICT (provider_sub_id) DO NOTHING;

-- name: EndTrialSubscription :exec
UPDATE user_subscriptions
SET status = 'cancelled', updated_at = NOW()
WHERE user_id = $1 AND provider = 'TRIAL' AND status = 'active';

-- name: CheckPaidPlanType :one
SELECT sub_type FROM user_subscriptions
WHERE user_id = $1 AND status = 'active' AND period_end > NOW() AND provider <> 'TRIAL'
ORDER BY (sub_type = 'premium-pro') DESC
LIMIT 1;

-- name: SyncPremiumFlags :exec
UPDATE users u
SET premium = EXISTS (
    SELECT 1 FROM user_subscriptions us
    WHERE us.user_id = u.id AND us.status = 'active' AND us.period_end > NOW()
)
WHERE u.premium IS DISTINCT FROM EXISTS (
    SELECT 1 FROM user_subscriptions us
    WHERE us.user_id = u.id AND us.status = 'active' AND us.period_end > NOW()
);

-- name: SetPaystackSubscriptionCode :execrows
UPDATE user_subscriptions
SET provider_sub_id = $2, updated_at = NOW()
WHERE user_id = $1
  AND provider = 'PAYSTACK'
  AND status = 'active'
  AND provider_sub_id NOT LIKE 'SUB_%';

-- name: PaystackSubscriptionExists :one
SELECT EXISTS (
    SELECT 1 FROM user_subscriptions WHERE provider_sub_id = $1
);

-- name: SetAutoRenew :exec
UPDATE user_subscriptions
SET auto_renew = $2, updated_at = NOW()
WHERE user_id = $1 AND provider = 'PAYSTACK' AND status = 'active';
