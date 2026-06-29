-- +goose Up
-- +goose StatementBegin
DROP VIEW IF EXISTS invoice_with_items CASCADE;
DROP VIEW IF EXISTS archived_invoice_with_items CASCADE;

ALTER TABLE invoice_item 
  ALTER COLUMN quantity TYPE NUMERIC(10, 2),
  ALTER COLUMN unit_price TYPE NUMERIC(17, 2),
  ALTER COLUMN total TYPE NUMERIC(20, 2);

ALTER TABLE receipt 
  ALTER COLUMN amount_paid TYPE NUMERIC(20, 2);

CREATE OR REPLACE VIEW invoice_with_items AS
SELECT
  i.id AS invoice_id,
  i.user_id,
  i.invoice_number,
  i.business_name,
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
  ) AS items
FROM invoice i
LEFT JOIN invoice_item ii ON i.id = ii.invoice_id
WHERE archived = false
GROUP BY i.id;

CREATE OR REPLACE VIEW archived_invoice_with_items AS
SELECT
  i.id AS invoice_id,
  i.user_id,
  i.invoice_number,
  i.business_name,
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
  ) AS items
FROM invoice i
LEFT JOIN invoice_item ii ON i.id = ii.invoice_id
WHERE archived = true
GROUP BY i.id;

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
    i.receipt_generated
FROM receipt r
INNER JOIN invoice_with_items i ON r.invoice_id = i.invoice_id;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP VIEW IF EXISTS receipt_with_items CASCADE;
DROP VIEW IF EXISTS invoice_with_items CASCADE;
DROP VIEW IF EXISTS archived_invoice_with_items CASCADE;

ALTER TABLE invoice_item 
  ALTER COLUMN quantity TYPE NUMERIC(15, 2),
  ALTER COLUMN unit_price TYPE NUMERIC(15, 2),
  ALTER COLUMN total TYPE NUMERIC(15, 2);

ALTER TABLE receipt 
  ALTER COLUMN amount_paid TYPE NUMERIC(15, 2);

CREATE OR REPLACE VIEW invoice_with_items AS
SELECT
  i.id AS invoice_id,
  i.user_id,
  i.invoice_number,
  i.business_name,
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
  ) AS items
FROM invoice i
LEFT JOIN invoice_item ii ON i.id = ii.invoice_id
WHERE archived = false
GROUP BY i.id;

CREATE OR REPLACE VIEW archived_invoice_with_items AS
SELECT
  i.id AS invoice_id,
  i.user_id,
  i.invoice_number,
  i.business_name,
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
  ) AS items
FROM invoice i
LEFT JOIN invoice_item ii ON i.id = ii.invoice_id
WHERE archived = true
GROUP BY i.id;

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
    i.receipt_generated
FROM receipt r
INNER JOIN invoice_with_items i ON r.invoice_id = i.invoice_id;
-- +goose StatementEnd