-- +goose Up

ALTER TABLE invoice
ADD COLUMN currency TEXT NOT NULL DEFAULT 'currency';