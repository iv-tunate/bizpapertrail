-- name: GetBusinessName :one
SELECT business_name FROM business_account WHERE id = $1;

-- name: GetUserBusinesses :many
SELECT * FROM business_account WHERE user_id = $1 
ORDER BY created_at ASC;

-- name: GetBusinessDetail :one
SELECT * FROM business_account WHERE id = $1 AND user_id = $2;

-- name: AddBusinessAccount :exec
INSERT INTO business_account(user_id, business_name, logo_url) VALUES($1, $2, $3);

-- name: UpdateBusinessAccount :execrows
UPDATE business_account
SET
    business_name = COALESCE(
        NULLIF(sqlc.arg(business_name)::text, ''),
        business_name
    ),
    logo_url = COALESCE(
        NULLIF(sqlc.arg(logo_url)::text, ''),
        logo_url
    ),
    updated_at = NOW()
WHERE id = sqlc.arg(business_id)
  AND user_id = sqlc.arg(user_id);

-- name: DeleteBusinessAccount :exec
DELETE FROM business_account WHERE id = $1 AND user_id = $2;

-- name: AddLogoUrl :one
UPDATE business_account
SET logo_url = $3,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2
RETURNING logo_url;

-- name: GetLogoUrl :one
SELECT logo_url FROM business_account WHERE id = $1 AND user_id = $2;

-- name: RemoveLogoUrl :exec
UPDATE business_account
SET logo_url = 'none',
    updated_at = NOW()
WHERE id = $1 AND user_id = $2;

-- name: BusinessBelongsToUser :one
SELECT EXISTS (SELECT 1 FROM business_account WHERE id = $1 AND user_id = $2);
