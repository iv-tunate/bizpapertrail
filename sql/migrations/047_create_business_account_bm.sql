-- +goose Up
CREATE TABLE
    business_account_manager (
        id UUID PRIMARY KEY NOT NULL DEFAULT gen_random_uuid (),
        business_id UUID NOT NULL REFERENCES business_account (id) ON DELETE CASCADE,
        business_manager_id UUID NOT NULL REFERENCES business_manager_account (id) ON DELETE CASCADE,
        created_at TIMESTAMPTZ NOT NULL DEFAULT now (),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT now (),
        UNIQUE (business_id, business_manager_id)
    );

ALTER TABLE business_manager_account
RENAME TO business_manager;