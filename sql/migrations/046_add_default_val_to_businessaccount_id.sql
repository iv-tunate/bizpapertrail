-- +goose Up
ALTER TABLE business_account
ALTER COLUMN id
SET DEFAULT gen_random_uuid ();