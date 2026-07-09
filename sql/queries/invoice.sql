-- name: CreateInvoice :one
INSERT INTO invoice(user_id, invoice_number, business_name, customer_name, customer_email, customer_phone, due_date, discount, tax, notes, delivery_address, po_number, status)
VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING id AS invoice_id;

-- name: AddInvoiceItems :copyfrom
INSERT INTO invoice_item (invoice_id, name, quantity, currency, unit, unit_price, total) 
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetInvoiceById :one
SELECT * FROM invoice_with_items WHERE invoice_id = $1;

-- name: GetUserInvoices :many
SELECT * FROM invoice_with_items 
WHERE user_id = $1 AND created_at < $2 
ORDER BY created_at DESC 
LIMIT 30;

-- name: GetArchivedUserInvoices :many
SELECT * FROM archived_invoice_with_items 
WHERE user_id = $1 AND created_at < $2 
ORDER BY created_at DESC 
LIMIT 30;

-- name: DeleteInvoice :exec
DELETE FROM invoice WHERE id = $1 AND user_id = $2;

-- name: DeleteInvoiceItems :exec
DELETE FROM invoice_item WHERE invoice_id = $1;

-- name: DeleteOldInvoicesBG :exec
DELETE FROM invoice i
USING users u
WHERE i.user_id = u.id
  AND i.archived_at < NOW() - INTERVAL '6 months'
  AND u.allow_delete_invoice_receipt = TRUE;

-- name: ArchiveOldInvoicesBG :exec
UPDATE invoice i
SET 
    archived = TRUE, 
    archived_at = NOW(), 
    updated_at = NOW()
FROM "users" u
WHERE i.user_id = u.id
  AND i.created_at < NOW() - INTERVAL '6 months'
  AND u.allow_delete_invoice_receipt = TRUE;

-- name: UpdateInvoice :one
UPDATE invoice
SET 
    customer_name    = COALESCE($3, customer_name),
    customer_email   = COALESCE($4, customer_email),
    customer_phone   = COALESCE($5, customer_phone),  
    due_date         = COALESCE($6, due_date),
    discount         = COALESCE($7, discount),
    tax              = COALESCE($8, tax),
    notes            = COALESCE($9, notes),
    delivery_address = COALESCE($10, delivery_address),
    po_number        = COALESCE($11, po_number),
    status           = COALESCE($12, status), 
    updated_at       = NOW()
WHERE id = $1 AND user_id = $2
RETURNING business_name, id;

-- name: UpdateInvoiceStatus :exec
UPDATE invoice SET status = $3, updated_at = NOW() WHERE id = $1 AND user_id = $2;

-- name: UpdateInvoiceReceiptGenerationStatusTrue :exec
UPDATE invoice SET receipt_generated = TRUE, updated_at = NOW() WHERE id = $1 AND user_id = $2;

-- name: UpdateInvoiceReceiptGenerationStatusFalse :exec
UPDATE invoice SET receipt_generated = FALSE, updated_at = NOW() WHERE id = $1 AND user_id = $2;

-- name: UnarchiveInvoice :exec
UPDATE invoice
SET archived = FALSE, archived_at = NULL, updated_at = NOW()
WHERE id = $1 AND user_id = $2;

-- name: ArchiveInvoice :exec
UPDATE invoice
SET archived = TRUE, archived_at = NOW(), updated_at = NOW()
WHERE id = $1 AND user_id = $2;

-- name: UpdateInvoiceWithLink :exec
UPDATE invoice
SET invoice_link = $2 WHERE id = $1;

-- name: GetInvoiceLink :one
SELECT invoice_link from invoice WHERE id = $1;

-- name: GetInvoiceLinksDueOneDay :many
SELECT 
  i.id AS invoice_id,
  i.invoice_link, 
  i.customer_email, 
  i.customer_name, 
  i.business_name,
  i.invoice_number,
  (i.due_date)::TEXT AS due_date, 
  (MAX(ii.currency)::TEXT || ' ' || SUM(ii.total)::TEXT)::TEXT AS total
  FROM invoice i 
  INNER JOIN invoice_item ii ON i.id = ii.invoice_id
  INNER JOIN users u ON i.user_id = u.id
  WHERE u.premium = TRUE 
  AND i.receipt_generated = FALSE
  AND i.status != 'paid' AND i.status != 'cancelled'
  AND i.due_date >= NOW() 
  AND i.due_date <= NOW() + INTERVAL '1 day'
  AND i.customer_email IS NOT NULL 
  AND i.customer_email != ''
  GROUP BY i.id
  ORDER BY i.due_date ASC;

-- name: GetDueInvoicesLink :many
SELECT
  i.id AS invoice_id,
  i.business_name,
  i.invoice_number,
  i.invoice_link,
  i.customer_email,
  i.customer_name,
  (i.due_date)::TEXT as due_date,
  (MAX(ii.currency)::TEXT || ' ' || SUM(ii.total)::TEXT)::TEXT AS total
  FROM invoice i 
  INNER JOIN invoice_item ii ON i.id = ii.invoice_id
  INNER JOIN users u ON i.user_id = u.id
  WHERE u.premium = TRUE 
  AND i.receipt_generated = FALSE
  AND i.status != 'paid' AND i.status != 'cancelled'
  AND i.due_date >= NOW() - INTERVAL '1 day'
  AND i.customer_email IS NOT NULL AND i.customer_email != ''
  GROUP BY i.id
  ORDER BY i.due_date ASC;