-- name: AddPaymentDetail :exec
INSERT INTO payment_details (
    user_id, 
    amount_paid, 
    currency, 
    payment_status, 
    subscription_id, 
    provider_order_id, 
    provider
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (provider_order_id)
DO UPDATE SET 
    payment_status = COALESCE(EXCLUDED.payment_status, payment_details.payment_status),
    subscription_id = COALESCE(EXCLUDED.subscription_id, payment_details.subscription_id),
    updated_at = NOW();
    
-- name: GetPaymentDetail :one
SELECT * FROM payment_details
WHERE id = $1;

-- name: GetPaymentDetailsByUserId :many
SELECT * FROM payment_details
WHERE user_id = $1 AND created_at < $2 
ORDER BY created_at DESC
LIMIT 30;

-- name: GetPaymentDetailsByUserIdAdmin :many
SELECT * FROM payment_details
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT 50;

-- name: GetPaymentDetailByReference :one
SELECT * FROM payment_details
WHERE provider_order_id = $1
LIMIT 1;

-- name: UpdatePaymentStatus :exec
UPDATE payment_details
SET payment_status = $2, updated_at = NOW()
WHERE provider_order_id = $1;

-- name: PaymentAlreadyRecorded :one
SELECT EXISTS (
    SELECT 1 FROM payment_details
    WHERE provider_order_id = $1 AND payment_status = 'success'
);
