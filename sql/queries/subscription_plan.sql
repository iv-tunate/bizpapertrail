-- name: AddPlan :exec
INSERT INTO subscription_plans (plan_name, duration_months, price, variant_id) 
VALUES ($1, $2, $3, $4);

-- name: AddPlans :copyfrom
INSERT INTO subscription_plans (plan_name, duration_months, price, variant_id)
VALUES ($1, $2, $3, $4);

-- name: GetPlan :one
SELECT *
FROM subscription_plans
WHERE id = $1;

-- name: GetPlans :many
SELECT *
FROM subscription_plans
ORDER BY price ASC;

-- name: UpdatePlan :exec
UPDATE subscription_plans
SET plan_name = COALESCE($1, plan_name),
duration_months = COALESCE($2, duration_months),
price = COALESCE($3, price),
variant_id = COALESCE($4, variant_id),
updated_at = now()
WHERE id = $5;

-- name: DeletePlan :exec
DELETE FROM subscription_plans
WHERE id = $1;