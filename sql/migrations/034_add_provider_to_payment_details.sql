-- +goose Up

ALTER TABLE payment_details
ADD COLUMN provider TEXT NOT NULL;

-- +goose Down

ALTER TABLE payment_details
DROP COLUMN provider;