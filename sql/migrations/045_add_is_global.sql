-- +goose Up
ALTER TABLE custom_policies
ADD COLUMN is_global BOOLEAN DEFAULT FALSE;