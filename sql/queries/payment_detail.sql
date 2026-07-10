-- name: AddPaymentDetail :exec
INSERT INTO payment_details(user_id, amount_paid, currency, payment_status, subscription_id, provider_order_id)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (provider_order_id)
DO UPDATE SET payment_status = EXCLUDED.payment_status, updated_at = NOW();

-- name: GetPaymentDetail :one
SELECT * FROM payment_details
WHERE id = $1;

-- name: GetPaymentDetailsByUserId :many
SELECT * FROM payment_details
WHERE user_id = $1 AND created_at < $2 
ORDER BY created_at DESC;