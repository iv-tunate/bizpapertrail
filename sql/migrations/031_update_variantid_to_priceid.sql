-- +goose Up

ALTER TABLE subscription_plans
RENAME COLUMN variant_id TO price_id;

-- +goose Down
ALTER TABLE subscription_plans
RENAME COLUMN price_id TO variant_id;