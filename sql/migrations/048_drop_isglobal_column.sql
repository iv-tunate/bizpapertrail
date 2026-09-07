-- +goose Up
ALTER TABLE custom_policies
DROP COLUMN is_global;