-- +goose Up

ALTER TABLE subscription_plans
ADD COLUMN sub_type TEXT DEFAULT 'premium';

