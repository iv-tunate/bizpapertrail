-- name: CreateReceipt :one
INSERT INTO receipt(invoice_id, user_id, customer_name, customer_email, customer_phone, amount_paid, payment_method, payment_date, notes)
VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id;

-- name: UpdateReceipt :exec
UPDATE receipt
SET 
    customer_name = COALESCE($1, customer_name),
    customer_email = COALESCE($2, customer_email),
    customer_phone = COALESCE($3, customer_phone),
    amount_paid = COALESCE($4, amount_paid),
    payment_method = COALESCE($5, payment_method),
    payment_date = COALESCE($6, payment_date),
    notes = COALESCE($7, notes),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2;

-- name: GetReceipts :many
SELECT * FROM receipt
WHERE user_id = $1 
AND created_at < $2 
AND archived = FALSE
ORDER BY created_at DESC 
LIMIT 30;

-- name: GetArchivedReceipts :many
SELECT * FROM receipt
WHERE user_id = $1 
AND created_at < $2 
AND archived = TRUE
ORDER BY created_at DESC LIMIT 30;

-- name: GetReceiptByID :one
SELECT
    r.id AS receipt_id,
    r.amount_paid,
    r.payment_method,
    r.payment_date,
    r.notes AS receipt_notes,
    r.created_at AS receipt_issued_at,
    i.customer_email,
    i.customer_name,
    i.customer_phone,
    i.user_id,
    i.business_name,
    i.discount,
    i.tax,
    i.delivery_address,
    i.po_number,
    i.invoice_number,
    i.notes AS invoice_notes,
    i.items
FROM receipt r
INNER JOIN invoice_with_items i ON r.invoice_id = i.invoice_id
WHERE r.id = $1 AND i.user_id = $2;

-- name: DeleteOldReceipts :exec
DELETE FROM receipt r
USING invoice i, users u
WHERE u.id = r.id AND r.invoice_id = i.id 
AND i.archived = TRUE
AND i.archived_at < NOW() - INTERVAL '6 months'
AND u.allow_delete_invoice_receipt = TRUE; 

-- name: DeleteReceipt :exec
DELETE FROM receipt WHERE user_id = $1 AND id = $2;

-- name: ArchiveReceipt :exec
UPDATE receipt
SET archived = TRUE, archived_at = NOW(), updated_at = NOW()
WHERE id = $1 AND user_id = $2;

-- name: UnarchiveReceipt :exec
UPDATE receipt
SET archived = FALSE, archived_at = NULL, updated_at = NOW()
WHERE id = $1 AND user_id = $2;