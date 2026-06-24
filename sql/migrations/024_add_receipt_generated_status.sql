-- +goose Up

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

-- +goose Down
DROP VIEW IF EXISTS receipt_with_items;