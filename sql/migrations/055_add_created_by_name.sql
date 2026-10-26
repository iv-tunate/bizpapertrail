-- +goose Up
-- +goose StatementBegin

ALTER TABLE invoice ADD COLUMN created_by_name TEXT NOT NULL DEFAULT '';
ALTER TABLE receipt ADD COLUMN created_by_name TEXT NOT NULL DEFAULT '';

CREATE OR REPLACE VIEW invoice_with_items AS
SELECT
  i.id AS invoice_id,
  i.user_id,
  i.invoice_number,
  ba.business_name,
  ba.id as business_id,
  i.customer_name,
  i.customer_email,
  i.customer_phone,
  i.due_date,
  i.discount,
  i.tax,
  i.notes,
  i.delivery_address,
  i.po_number,
  i.status,
  i.archived,
  i.archived_at,
  i.created_at,
  i.updated_at,
  i.receipt_generated,
  COALESCE(
    json_agg(
      json_build_object(
        'id', ii.id,
        'item_name', ii.name,
        'quantity', ii.quantity,
        'unit_price', ii.unit_price,
        'currency', ii.currency,
        'unit', ii.unit,
        'total', ii.total
      )
    ) FILTER (WHERE ii.id IS NOT NULL),
    '[]'::json
  ) AS items,
  i.template_key,
  i.created_by_name
FROM invoice i
LEFT JOIN invoice_item ii ON i.id = ii.invoice_id
LEFT JOIN business_account ba ON i.business_id = ba.id
WHERE archived = false
GROUP BY i.id, ba.business_name, ba.id;

CREATE OR REPLACE VIEW archived_invoice_with_items AS
SELECT
  i.id AS invoice_id,
  i.user_id,
  i.invoice_number,
  ba.business_name,
  ba.id as business_id,
  i.customer_name,
  i.customer_email,
  i.customer_phone,
  i.due_date,
  i.discount,
  i.tax,
  i.notes,
  i.delivery_address,
  i.po_number,
  i.status,
  i.archived,
  i.archived_at,
  i.created_at,
  i.updated_at,
  i.receipt_generated,
  COALESCE(
    json_agg(
      json_build_object(
        'id', ii.id,
        'item_name', ii.name,
        'quantity', ii.quantity,
        'unit_price', ii.unit_price,
        'currency', ii.currency,
        'unit', ii.unit,
        'total', ii.total
      )
    ) FILTER (WHERE ii.id IS NOT NULL),
    '[]'::json
  ) AS items,
  i.template_key,
  i.created_by_name
FROM invoice i
LEFT JOIN invoice_item ii ON i.id = ii.invoice_id
LEFT JOIN business_account ba ON i.business_id = ba.id
WHERE archived = true
GROUP BY i.id, ba.business_name, ba.id;

CREATE OR REPLACE VIEW receipt_with_items AS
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
    i.business_id,
    i.discount,
    i.tax,
    i.delivery_address,
    i.po_number,
    i.invoice_number,
    i.notes AS invoice_notes,
    i.items,
    (i.items->0->>'currency')::text AS currency,
    r.archived,
    r.archived_at,
    i.receipt_generated,
    i.template_key,
    r.created_by_name
FROM receipt r
INNER JOIN invoice_with_items i ON r.invoice_id = i.invoice_id;

-- +goose StatementEnd

-- +goose Down
SELECT 1;
