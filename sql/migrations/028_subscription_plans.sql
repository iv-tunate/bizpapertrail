-- +goose Up

CREATE TABLE subscription_plans(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    plan_name VARCHAR(60) UNIQUE NOT NULL,
    duration_months INT NOT NULL DEFAULT 1,
    price NUMERIC(10, 2) NOT NULL,
    variant_id TEXT UNIQUE NOT NULL,   
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE subscription_plans;