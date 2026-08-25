-- +goose Up

UPDATE subscription_plans
SET price = 17.82
WHERE plan_name = '6-Months Premium';

UPDATE subscription_plans
SET plan_name = '3-Months Premium', 
price = 9.65
WHERE plan_name = 'Quarterly Premium';

UPDATE subscription_plans
SET  price = 3.71
WHERE plan_name = '1-Month Premium';

-- UPDATE subscription_plans
-- SET price = 17.82, plan_name = '6-Months Premium'
-- WHERE plan_name = '6-Months Plan';

-- UPDATE subscription_plans
-- SET  plan_name = '3-Months Premium', 
-- price = 9.65
-- WHERE plan_name = '3-Months Plan';

-- UPDATE subscription_plans
-- SET plan_name = '1-Month Premium', price = 3.71
-- WHERE plan_name = '1-Month Plan';

INSERT INTO subscription_plans (plan_name, duration_months, price, price_id, plan_code, sub_type)
VALUES  ('1-Year Premium', 12, 37.13, 'pi_placeholder1', 'PLN_0a6bcije0np8wl6', 'premium'),
        ('1-Month Premium Pro', 1, 5.20, 'pi_placeholder2', 'PLN_kfgj6irpw7o3xjp', 'premium-pro'),
        ('3-Months Premium Pro', 3, 13.37, 'pi_placeholder3', 'PLN_ontcccedmxk852a', 'premium-pro'),
        ('6-Months Premium Pro', 6, 24.95, 'pi_placeholder4', 'PLN_aopwt42ffcllwpm', 'premium-pro'),
        ('1-Year Premium Pro', 12, 51.98, 'pi_placeholder5', 'PLN_y5z30o09dty8y5e', 'premium-pro');