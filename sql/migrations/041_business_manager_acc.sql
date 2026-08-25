-- +goose Up

CREATE TABLE business_manager_account(
    id UUID PRIMARY KEY NOT NULL DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    email TEXT NOT NULL,
    passwordHash TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'staff',
    business_id UUID NOT NULL REFERENCES business_account(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_login_at TIMESTAMP NOT NULL DEFAULT NOW(),
    last_login_device TEXT NOT NULL DEFAULT 'N/A',
    owner_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE
);