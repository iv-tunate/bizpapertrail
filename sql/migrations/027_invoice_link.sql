-- +goose Up

ALTER TABLE invoice ADD COLUMN invoice_link TEXT NOT NULL DEFAULT 'N/A';

-- +goose Down

ALTER TABLE invoice DROP COLUMN invoice_link;