-- +goose Up
UPDATE subscription_plans
SET
    price = 18.80,
    plan_name = '6-Months Premium'
WHERE
    plan_name = '6-Months Plan';

UPDATE subscription_plans
SET
    plan_name = '3-Months Premium',
    price = 9.84
WHERE
    plan_name = '3-Months Plan';

UPDATE subscription_plans
SET
    plan_name = '1-Month Premium',
    price = 3.78
WHERE
    plan_name = '1-Month Plan';

INSERT INTO
    subscription_plans (
        plan_name,
        duration_months,
        price,
        price_id,
        plan_code,
        sub_type
    )
VALUES
    (
        '1-Year Premium',
        12,
        37.81,
        'pi_placeholder1',
        'PLN_0a6bcije0np8wl6',
        'premium'
    ),
    ('6');