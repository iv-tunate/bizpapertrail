-- +goose Up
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
        'currency', ii.currency,
        'total', ii.total
      )
    ) FILTER (WHERE ii.id IS NOT NULL),
    '[]'::json
  ) AS items
FROM invoice i
LEFT JOIN invoice_item ii ON i.id = ii.invoice_id
WHERE archived = TRUE
GROUP BY i.id;

-- +goose Down
DROP VIEW IF EXISTS archived_invoice_with_items;