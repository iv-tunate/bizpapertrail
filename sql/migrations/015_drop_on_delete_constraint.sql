-- +goose Up
ALTER TABLE receipt DROP CONSTRAINT IF EXISTS receipt_invoice_id_fkey;

ALTER TABLE receipt 
  ADD CONSTRAINT receipt_invoice_id_fkey 
  FOREIGN KEY (invoice_id) REFERENCES invoice(id) ON DELETE RESTRICT;

-- +goose Down
ALTER TABLE receipt DROP CONSTRAINT IF EXISTS receipt_invoice_id_fkey;
ALTER TABLE receipt 
  ADD CONSTRAINT receipt_invoice_id_fkey 
  FOREIGN KEY (invoice_id) REFERENCES invoice(id) ON DELETE CASCADE;