-- +goose Up

ALTER TABLE subscription_plans
ADD COLUMN plan_code TEXT UNIQUE;

UPDATE subscription_plans
SET plan_code = 'PLN_u3as7sw139d5n7d', price = 20.14
WHERE plan_name = '6-Months Plan';

UPDATE subscription_plans
SET plan_code = 'PLN_drpe5jmgqrfpzqo', plan_name = 'Quarterly Plan', 
price = 14.13
WHERE plan_name = '3-Months Plan';

UPDATE subscription_plans
SET plan_code = 'PLN_3edkilbsxrarq39', price = 3.62
WHERE plan_name = '1-Month Plan';

-- +goose Down

ALTER TABLE subscriptions_plans
DROP COLUMN plan_code;