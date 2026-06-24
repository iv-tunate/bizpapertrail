-- +goose Up

ALTER TABLE users ADD COLUMN last_login_device TEXT NOT NULL DEFAULT 'N/A';

-- +goose Down

ALTER TABLE users DROP COLUMN last_login_device;