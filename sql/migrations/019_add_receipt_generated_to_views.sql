-- +goose Up
DROP VIEW IF EXISTS invoice_with_items;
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

DROP VIEW IF EXISTS archived_invoice_with_items;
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

-- +goose Down
-- Revert to original views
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
  COALESCE(
    json_agg(
      json_build_object(
        'id', ii.id,
        'item_name', ii.name,
        'quantity', ii.quantity,
        'unit_price', ii.unit_price,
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
  COALESCE(
    json_agg(
      json_build_object(
        'id', ii.id,
        'item_name', ii.name,
        'quantity', ii.quantity,
        'unit_price', ii.unit_price,
        'total', ii.total
      )
    ) FILTER (WHERE ii.id IS NOT NULL),
    '[]'::json
  ) AS items
FROM invoice i
LEFT JOIN invoice_item ii ON i.id = ii.invoice_id
WHERE archived = true
GROUP BY i.id;
