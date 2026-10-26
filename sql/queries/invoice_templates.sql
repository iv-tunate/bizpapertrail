-- name: GetInvoiceTemplates :many
SELECT * FROM invoice_templates WHERE is_active = TRUE ORDER BY sort_order ASC;

-- name: GetInvoiceTemplateByKey :one
SELECT * FROM invoice_templates WHERE key = $1 AND is_active = TRUE;
