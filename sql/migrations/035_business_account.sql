-- +goose Up

CREATE TABLE business_account (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    business_name TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(user_id, business_name)
);

DROP VIEW IF EXISTS invoice_with_items CASCADE;
DROP VIEW IF EXISTS archived_invoice_with_items CASCADE;
DROP VIEW IF EXISTS receipt_with_items CASCADE;
ALTER TABLE users DROP CONSTRAINT IF EXISTS unique_business_name;
ALTER TABLE users DROP COLUMN business_name;
ALTER TABLE user_policies ADD COLUMN business_id UUID REFERENCES business_account(id);
ALTER TABLE invoice DROP COLUMN business_name;
ALTER TABLE invoice ADD COLUMN business_id UUID REFERENCES business_account(id);
ALTER TABLE user_subscriptions ADD COLUMN sub_type TEXT DEFAULT 'premium';

-- +goose Down
DROP TABLE IF EXISTS business_account;
ALTER TABLE users ADD COLUMN business_name TEXT;
ALTER TABLE users ADD CONSTRAINT unique_business_name UNIQUE (business_name);
ALTER TABLE user_policies DROP COLUMN business_id;
ALTER TABLE invoice DROP COLUMN business_id;
ALTER TABLE invoice ADD COLUMN business_name TEXT;