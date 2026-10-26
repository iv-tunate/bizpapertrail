-- +goose Up
ALTER TABLE subscription_plans
ADD COLUMN ngn_price NUMERIC(12, 2);

ALTER TABLE subscription_plans
ADD COLUMN is_active BOOLEAN NOT NULL DEFAULT TRUE;

UPDATE subscription_plans
SET
    price = 4.99,
    ngn_price = 6741
WHERE
    sub_type = 'premium'
    AND duration_months = 1;

UPDATE subscription_plans
SET
    price = 12.99,
    ngn_price = 17550
WHERE
    sub_type = 'premium'
    AND duration_months = 3;

UPDATE subscription_plans
SET
    price = 22.99,
    ngn_price = 31060
WHERE
    sub_type = 'premium'
    AND duration_months = 6;

UPDATE subscription_plans
SET
    price = 39.99,
    ngn_price = 54027
WHERE
    sub_type = 'premium'
    AND duration_months = 12;

INSERT INTO
    subscription_plans (
        plan_name,
        duration_months,
        price,
        ngn_price,
        price_id,
        plan_code,
        sub_type,
        is_active
    )
VALUES
    (
        '1-Month Premium Pro',
        1,
        7.99,
        10795,
        'pri_pro_1m',
        'PLN_kfgj6irpw7o3xjp',
        'premium-pro',
        TRUE
    ),
    (
        '3-Months Premium Pro',
        3,
        20.99,
        28358,
        'pri_pro_3m',
        'PLN_ontcccedmxk852a',
        'premium-pro',
        TRUE
    ),
    (
        '6-Months Premium Pro',
        6,
        35.99,
        48625,
        'pri_pro_6m',
        'PLN_aopwt42ffcllwpm',
        'premium-pro',
        TRUE
    ),
    (
        '1-Year Premium Pro',
        12,
        64.99,
        87802,
        'pri_pro_12m',
        'PLN_y5z30o09dty8y5e',
        'premium-pro',
        TRUE
    );

CREATE INDEX IF NOT EXISTS user_subscriptions_user_status_idx ON user_subscriptions (user_id, status);

-- +goose Down
DELETE FROM subscription_plans
WHERE
    sub_type = 'premium-pro';

ALTER TABLE subscription_plans
DROP COLUMN is_active;

ALTER TABLE subscription_plans
DROP COLUMN ngn_price;