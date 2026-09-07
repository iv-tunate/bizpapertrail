-- name: CreateCustomPolicy :one
INSERT INTO custom_policies (title, description, user_id, business_id)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetCustomPoliciesByBusiness :many
SELECT * FROM custom_policies
WHERE user_id = $1 AND business_id = $2;

-- name: GetGlobalCustomPolicies :many
SELECT * FROM custom_policies
WHERE user_id = $1;

-- name: UpdateCustomPolicy :one
UPDATE custom_policies 
SET 
    title = COALESCE(NULLIF($3::TEXT, ''), title),
    description = COALESCE(NULLIF($4::TEXT, ''), description),
    updated_at = now()
WHERE id = $1 AND user_id = $2 AND business_id = $5
RETURNING *;

-- name: DeleteCustomPolicy :exec
DELETE FROM custom_policies
WHERE id = $1 AND user_id = $2 AND business_id = $3;

-- name: GetCustomPolicyById :one
SELECT * FROM custom_policies
WHERE id = $1 AND user_id = $2 AND business_id = $3;