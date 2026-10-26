-- +goose Up
UPDATE subscription_plans
SET
    price = 18.80,
    plan_name = '6-Months Premium'
WHERE
    plan_code = 'PLN_u3as7sw139d5n7d';

UPDATE subscription_plans
SET
    plan_name = '3-Months Premium',
    price = 9.84
WHERE
    plan_code = 'PLN_drpe5jmgqrfpzqo';

UPDATE subscription_plans
SET
    plan_name = '1-Month Premium',
    price = 3.78
WHERE
    plan_code = 'PLN_3edkilbsxrarq39';

UPDATE subscription_plans
SET
    price = 37.81,
    plan_name = '1-Year Premium'
WHERE
    plan_code = 'PLN_0a6bcije0np8wl6';

-- +goose Down
SELECT 1;