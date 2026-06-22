-- +goose Up

ALTER TABLE invoice_item
ADD COLUMN currency TEXT NOT NULL DEFAULT 'currency';

ALTER TABLE invoice
DROP COLUMN currency;