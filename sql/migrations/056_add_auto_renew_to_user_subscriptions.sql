-- +goose Up

ALTER TABLE user_subscriptions
    ADD COLUMN auto_renew BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down

ALTER TABLE user_subscriptions
    DROP COLUMN auto_renew;

