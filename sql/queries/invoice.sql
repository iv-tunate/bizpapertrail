-- name: CreateInvoice :one
INSERT INTO invoice(user_id, invoice_number, business_name, customer_name, customer_email, customer_phone, due_date, discount, tax, notes, delivery_address, po_number, status)
VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING id AS invoice_id;

-- name: AddInvoiceItems :copyfrom
INSERT INTO invoice_item (invoice_id, name, quantity, unit, unit_price, total) 
VALUES ($1, $2, $3, $4, $5, $6);

-- name: GetInvoiceById :one
SELECT * FROM invoice_with_items WHERE invoice_id = $1 AND user_id = $2;

-- name: GetUserInvoices :many
SELECT * FROM invoice_with_items 
WHERE user_id = $1 AND created_at < $2 
ORDER BY created_at DESC 
LIMIT 30;

-- name: DeleteInvoice :exec
DELETE FROM invoice WHERE id = $1 AND user_id = $2;

-- name: DeleteInvoiceItems :exec
DELETE FROM invoice_item WHERE invoice_id = $1;

-- name: DeleteOverDueInvoiceById :exec
DELETE FROM invoice WHERE id = $1 AND user_id = $2 AND due_date < NOW();

-- name: DeleteOldInvoicesBG :exec
DELETE FROM invoice i
USING users u
WHERE i.user_id = u.id
  AND i.archived_at < NOW() - INTERVAL '6 months'
  AND u.allow_delete_invoice_receipt = TRUE;

-- name: DeleteOldInvoiceById :exec
DELETE FROM invoice WHERE id = $1 AND user_id = $2;

-- name: UpdateInvoice :exec
UPDATE invoice
SET 
    business_name    = COALESCE($3, business_name),   
    customer_name    = COALESCE($4, customer_name),
    customer_email   = COALESCE($5, customer_email),
    customer_phone   = COALESCE($6, customer_phone),  
    due_date         = COALESCE($7, due_date),
    discount         = COALESCE($8, discount),
    tax              = COALESCE($9, tax),
    notes            = COALESCE($10, notes),
    delivery_address = COALESCE($11, delivery_address),
    po_number        = COALESCE($12, po_number),
    status           = COALESCE($13, status), 
    updated_at       = NOW()
WHERE id = $1 AND user_id = $2;

-- name: UpdateInvoiceStatus :exec
UPDATE invoice SET status = $3, updated_at = NOW() WHERE id = $1 AND user_id = $2;

-- name: UpdateInvoiceReceiptGenerationStatus :exec
UPDATE invoice SET receipt_generated = $3, updated_at = NOW() WHERE id = $1 AND user_id = $2;

-- name: UnarchiveInvoice :exec
UPDATE invoice
SET archived = FALSE, archived_at = NULL, updated_at = NOW()
WHERE id = $1 AND user_id = $2;

-- name: ArchiveInvoice :exec
UPDATE invoice
SET archived = TRUE, archived_at = NOW(), updated_at = NOW()
WHERE id = $1 AND user_id = $2;