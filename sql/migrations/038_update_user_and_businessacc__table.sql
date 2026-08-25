-- +goose Up

ALTER TABLE users
DROP COLUMN IF EXISTS logo_url;

ALTER TABLE business_account
ADD COLUMN logo_url TEXT DEFAULT 'none';