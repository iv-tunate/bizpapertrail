-- name: AddBusinessAccount :exec
INSERT INTO business_manager_account (
        name,
        email,
        passwordHash,
        role,
        business_id,
        owner_id
    )
VALUES ($1, $2, $3, $4, $5, $6);

-- name: GetBusinessManagerAccountByEmail :one
SELECT * FROM business_manager_account WHERE email = $1;

-- name: GetBusinessManagerAccountById :one
SELECT * FROM business_manager_account WHERE id = $1;

-- name: GetBusinessManagerAccountsByBusinessId :many
SELECT * FROM business_manager_account WHERE business_id = $1;

-- name: UpdateBusinessManagerAccount :exec
UPDATE business_manager_account
SET name = COALESCE($3, name),
    email = COALESCE($4, email),
    updated_at = NOW()
 WHERE userId = $1 AND businessId = $2;

 -- name: RemoveBusinessManagerAccountFromBusiness :exec
DELETE FROM business_manager_account WHERE id = $1 AND business_id = $2;