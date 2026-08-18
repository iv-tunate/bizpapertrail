-- name: GetBusinessName :one
SELECT business_name FROM business_account WHERE id = $1;

-- name: GetUserBusinesses :many
SELECT * FROM business_account WHERE user_id = $1;

-- name: AddBusinessAccount :exec
INSERT INTO business_account(user_id, business_name) VALUES($1, $2);

-- name: UpdateBusinessAccount :exec
UPDATE business_account SET business_name = $2, updated_at = NOW() WHERE id = $1;

-- name: DeleteBusinessAccount :exec
DELETE FROM business_account WHERE id = $1;
