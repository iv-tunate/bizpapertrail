-- name: CreateInvoice :one
INSERT INTO invoice(user_id, invoice_number, business_id, customer_name, customer_email, customer_phone, due_date, discount, tax, notes, delivery_address, po_number, status, template_key, created_by_name)
VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
RETURNING id AS invoice_id;

-- name: AddInvoiceItems :copyfrom
INSERT INTO invoice_item (invoice_id, name, quantity, currency, unit, unit_price, total) 
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetInvoiceById :one
SELECT * FROM invoice_with_items WHERE invoice_id = $1;

-- name: GetInvoiceScope :one
SELECT user_id, business_id FROM invoice WHERE id = $1;

-- name: GetInvoiceCustomerEmail :one
SELECT customer_email FROM invoice WHERE id = $1 AND user_id = $2;

-- name: GetUserInvoices :many
SELECT * FROM invoice_with_items 
WHERE user_id = $1 AND business_id = $2 AND created_at < $3 
ORDER BY created_at DESC 
LIMIT 30;

-- name: GetArchivedUserInvoices :many
SELECT * FROM archived_invoice_with_items 
WHERE user_id = $1 AND business_id = $2 AND created_at < $3 
ORDER BY created_at DESC 
LIMIT 30;

-- name: DeleteInvoice :exec
DELETE FROM invoice WHERE id = $1 AND user_id = $2 AND business_id = $3;

-- name: DeleteInvoiceItems :exec
DELETE FROM invoice_item WHERE invoice_id = $1;

-- name: DeleteOldInvoicesBG :exec
DELETE FROM invoice i
USING users u
WHERE i.user_id = u.id
  AND i.archived_at < NOW() - INTERVAL '6 weeks'
  AND u.allow_delete_invoice_receipt = TRUE;

-- name: ArchiveOldInvoicesBG :exec
UPDATE invoice i
SET 
    archived = TRUE, 
    archived_at = NOW(), 
    updated_at = NOW()
FROM "users" u
WHERE i.user_id = u.id
  AND i.created_at < NOW() - INTERVAL '1 month'
  AND u.allow_delete_invoice_receipt = TRUE;

-- name: UpdateInvoice :one
WITH invoice_detail AS (
  UPDATE invoice
  SET 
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
      template_key     = COALESCE(NULLIF($14::text, ''), template_key),
      created_by_name  = COALESCE(NULLIF($15::text, ''), created_by_name),
      updated_at       = NOW()
  WHERE invoice.id = $1 AND invoice.user_id = $2 AND invoice.business_id = $3
  RETURNING business_id, id AS updated_invoice_id
),
joined_data AS (
  SELECT 
    di.updated_invoice_id AS invoice_id, 
    ba.business_name, 
    ba.id AS business_id 
  FROM business_account ba
  INNER JOIN invoice_detail di ON di.business_id = ba.id
)
SELECT invoice_id, business_name, business_id 
FROM joined_data;

-- name: UpdateInvoiceStatus :exec
UPDATE invoice SET status = $3, updated_at = NOW() WHERE id = $1 AND user_id = $2;

-- name: UpdateInvoiceReceiptGenerationStatusTrue :exec
UPDATE invoice SET receipt_generated = TRUE, status = 'Paid', updated_at = NOW() WHERE id = $1 AND user_id = $2;

-- name: UpdateInvoiceReceiptGenerationStatusFalse :exec
UPDATE invoice SET receipt_generated = FALSE, status = 'Sent', updated_at = NOW() WHERE id = $1 AND user_id = $2;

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
  ba.business_name,
  i.invoice_number,
  (i.due_date)::TEXT AS due_date, 
  (MAX(ii.currency)::TEXT || ' ' || SUM(ii.total)::TEXT)::TEXT AS total
  FROM invoice i 
  INNER JOIN invoice_item ii ON i.id = ii.invoice_id
  INNER JOIN users u ON i.user_id = u.id
  INNER JOIN business_account ba ON i.business_id = ba.id
  WHERE u.premium = TRUE 
  AND i.receipt_generated = FALSE
  AND i.status != 'paid' AND i.status != 'cancelled'
  AND i.due_date >= NOW() 
  AND i.due_date <= NOW() + INTERVAL '1 day'
  AND i.customer_email IS NOT NULL 
  AND i.customer_email != ''
  GROUP BY i.id, ba.id, ba.business_name
  ORDER BY i.due_date ASC;

-- name: GetDueInvoicesLink :many
SELECT
  i.id AS invoice_id,
  ba.business_name,
  i.invoice_number,
  i.invoice_link,
  i.customer_email,
  i.customer_name,
  (i.due_date)::TEXT as due_date,
  (MAX(ii.currency)::TEXT || ' ' || SUM(ii.total)::TEXT)::TEXT AS total
  FROM invoice i 
  INNER JOIN invoice_item ii ON i.id = ii.invoice_id
  INNER JOIN users u ON i.user_id = u.id
  INNER JOIN business_account ba ON i.business_id = ba.id
  WHERE u.premium = TRUE 
  AND i.receipt_generated = FALSE
  AND i.status != 'paid' AND i.status != 'cancelled'
  AND i.due_date >= NOW() - INTERVAL '1 day'
  AND i.customer_email IS NOT NULL AND i.customer_email != ''
  GROUP BY i.id, ba.id, ba.business_name
  ORDER BY i.due_date ASC;