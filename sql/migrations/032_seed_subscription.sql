-- +goose Up
INSERT INTO subscription_plans (plan_name, duration_months, price, price_id)
VALUES ('1-Month Plan', 1, 6.99, 'pri_01kx8kevcjx3aas6306nr0r2c6'),
       ('3-Months Plan', 3, 17.99, 'pri_01kx8ksfzmsfr4ptqrz2ty12cs'),
       ('6-Months Plan', 6, 33.99, 'pri_01kx8kx210ma2kxnq5s982tjvm');

-- +goose Down
DELETE FROM subscription_plans WHERE price_id IN ('pri_01kx8kevcjx3aas6306nr0r2c6', 'pri_01kx8ksfzmsfr4ptqrz2ty12cs', 'pri_01kx8kx210ma2kxnq5s982tjvm');