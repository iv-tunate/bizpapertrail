-- name: AddPolicies :copyfrom
INSERT INTO policies(title, description, category)
VALUES($1, $2, $3);

-- name: AddPolicy :exec
INSERT INTO policies(title, description, category)
VALUES($1, $2, $3);

-- name: GetPolicies :many
SELECT * FROM policies
ORDER BY category;

-- name: GetPoliciesByCategory :many
SELECT * FROM policies
WHERE category = $1;

-- name: GetPolicyByID :one
SELECT  * FROM policies
WHERE id = $1;

-- name: UpdatePolicy :exec
UPDATE policies
SET 
    title = COALESCE($2, title),
    description = COALESCE($3, description),
    category = COALESCE($4, category),
    updated_at = now()
WHERE id = $1;

-- name: DeletePolicy :one
DELETE FROM policies
WHERE id = $1
RETURNING *;

-- name: GetUserPolicies :many
SELECT p.id, p.title, p.description, p.category, p.created_at, p.updated_at
FROM policies p
INNER JOIN user_policies up ON up.policy_id = p.id
WHERE up.user_id = $1 AND up.business_id = $2
ORDER BY p.category;

-- name: AddUserPolicy :one
INSERT INTO user_policies(user_id, business_id, policy_id)
VALUES($1, $2, $3)
RETURNING *;

-- name: AddUserPolicies :copyfrom
INSERT INTO user_policies(user_id, business_id, policy_id)
VALUES($1, $2, $3);

-- name: RemoveUserPolicy :exec
DELETE FROM user_policies
WHERE user_id = $1 AND business_id = $2 AND policy_id = $3;

-- name: GetUserPolicyIDs :many
SELECT policy_id FROM user_policies
WHERE user_id = $1 AND business_id = $2;

