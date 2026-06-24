-- +goose Up

ALTER TABLE users ADD COLUMN last_login_at TIMESTAMP NOT NULL DEFAULT NOW();

-- +goose Down

ALTER TABLE users DROP COLUMN last_login_at;