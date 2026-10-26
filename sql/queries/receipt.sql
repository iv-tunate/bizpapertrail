-- name: CreateReceipt :one
INSERT INTO receipt(invoice_id, user_id, customer_name, customer_email, customer_phone, amount_paid, payment_method, payment_date, notes, created_by_name)
VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id;

-- name: UpdateReceipt :exec
UPDATE receipt
SET 
    customer_name = COALESCE($3, customer_name),
    customer_email = COALESCE($4, customer_email),
    customer_phone = COALESCE($5, customer_phone),
    payment_method = COALESCE($6, payment_method),
    payment_date = COALESCE($7, payment_date),
    notes = COALESCE($8, notes),
    created_by_name = COALESCE(NULLIF($9::text, ''), created_by_name),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2;

-- name: GetReceipts :many
SELECT * FROM receipt_with_items
WHERE user_id = $1
AND business_id = $2
AND receipt_issued_at < $3 
AND archived = FALSE
ORDER BY receipt_issued_at DESC 
LIMIT 30;

-- name: GetArchivedReceipts :many
SELECT * FROM receipt_with_items
WHERE user_id = $1
AND business_id = $2
AND receipt_issued_at < $3 
AND archived = TRUE
ORDER BY receipt_issued_at DESC LIMIT 30;

-- name: GetReceiptScope :one
SELECT r.user_id AS receipt_user_id, i.user_id AS invoice_user_id, i.business_id
FROM receipt r INNER JOIN invoice i ON i.id = r.invoice_id
WHERE r.id = $1;

-- name: GetReceiptByID :one
SELECT * FROM receipt_with_items WHERE receipt_id = $1 AND user_id = $2;

-- name: DeleteOldReceipts :exec
DELETE FROM receipt r
USING invoice i, users u
WHERE u.id = r.id AND r.invoice_id = i.id 
AND i.archived = TRUE
AND i.archived_at < NOW() - INTERVAL '6 weeks'
AND u.allow_delete_invoice_receipt = TRUE; 

-- name: DeleteReceipt :one
DELETE FROM receipt WHERE user_id = $1 AND id = $2
RETURNING invoice_id;

-- name: ArchiveReceipt :exec
UPDATE receipt
SET archived = TRUE, archived_at = NOW(), updated_at = NOW()
WHERE id = $1 AND user_id = $2;

-- name: UnarchiveReceipt :exec
UPDATE receipt
SET archived = FALSE, archived_at = NULL, updated_at = NOW()
WHERE id = $1 AND user_id = $2;