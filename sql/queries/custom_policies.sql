-- name: CreateCustomPolicy :one
INSERT INTO custom_policies (title, description, user_id, business_id, is_global)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetCustomPoliciesByBusiness :many
SELECT * FROM custom_policies
WHERE user_id = $1 AND business_id = $2;

-- name: GetGlobalCustomPolicies :many
SELECT * FROM custom_policies
WHERE user_id = $1 AND is_global = true;

-- name: UpdateCustomPolicy :one
UPDATE custom_policies
SET 
    title = COALESCE(NULLIF($3, ''), title),
    description = COALESCE(NULLIF($4, ''), description),
    is_global = COALESCE($5, is_global),
    updated_at = now()
WHERE id = $1 AND user_id = $2
RETURNING *;

-- name: DeleteCustomPolicy :exec
DELETE FROM custom_policies
WHERE id = $1 AND user_id = $2;

