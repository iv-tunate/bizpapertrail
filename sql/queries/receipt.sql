-- name: CreateReceipt :one
INSERT INTO receipt(invoice_id, user_id, customer_name, customer_email, customer_phone, amount_paid, payment_method, payment_date, notes)
VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9)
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
    updated_at = NOW()
WHERE id = $1 AND user_id = $2;

-- name: GetReceipts :many
SELECT * FROM receipt_with_items
WHERE business_id = $1
AND receipt_issued_at < $2 
AND archived = FALSE
ORDER BY receipt_issued_at DESC 
LIMIT 30;

-- name: GetArchivedReceipts :many
SELECT * FROM receipt_with_items
WHERE business_id = $1
AND receipt_issued_at < $2 
AND archived = TRUE
ORDER BY receipt_issued_at DESC LIMIT 30;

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