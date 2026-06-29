-- +goose Up

ALTER TABLE users 
ADD COLUMN logo_url TEXT NOT NULL DEFAULT 'none';

-- +goose Down

ALTER TABLE users 
DROP COLUMN logo_url;