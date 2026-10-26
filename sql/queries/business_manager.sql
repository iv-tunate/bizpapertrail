-- name: CreateBusinessManager :one
INSERT INTO business_manager (name, email, passwordhash, owner_id)
VALUES ($1, $2, $3, $4)
RETURNING id, name, email, owner_id, role, verified, must_reset_password, created_at, updated_at;

-- name: GetManagerLoginDetails :one
SELECT id, name, email, passwordhash, owner_id, verified, must_reset_password, last_login_device
FROM business_manager WHERE email = $1;

-- name: GetManagerByEmail :one
SELECT id, name, email, owner_id, role, verified, must_reset_password, created_at, updated_at
FROM business_manager WHERE email = $1;

-- name: CheckManagerExistsViaEmail :one
SELECT name, TRUE AS exists FROM business_manager WHERE email = $1;

-- name: ChangeManagerPassword :exec
UPDATE business_manager
SET passwordhash = $1, must_reset_password = FALSE, verified = TRUE, updated_at = NOW()
WHERE email = $2;

-- name: UpdateManagerLastLoginDevice :exec
UPDATE business_manager SET last_login_device = $2, last_login_at = NOW() WHERE email = $1;

-- name: GetManagerSession :one
SELECT
    m.id, m.name, m.email, m.owner_id, m.verified, m.must_reset_password,
    o.verified AS owner_verified,
    o.blacklisted AS owner_blacklisted,
    COALESCE((
        SELECT us.sub_type FROM user_subscriptions us
        WHERE us.user_id = o.id AND us.status = 'active' AND us.period_end > NOW()
        ORDER BY (us.sub_type = 'premium-pro') DESC
        LIMIT 1
    ), '')::text AS owner_sub_type
FROM business_manager m
INNER JOIN users o ON o.id = m.owner_id
WHERE m.id = $1;

-- name: GetManagerBusinesses :many
SELECT b.* FROM business_account b
INNER JOIN business_account_manager j ON j.business_id = b.id
INNER JOIN business_manager m ON m.id = j.business_manager_id
WHERE m.id = $1 AND b.user_id = m.owner_id
ORDER BY b.created_at ASC;

-- name: ListTeamMembers :many
SELECT
    m.id, m.name, m.email, m.verified, m.must_reset_password, m.created_at, m.updated_at, m.last_login_at,
    COALESCE(array_agg(j.business_id) FILTER (WHERE j.business_id IS NOT NULL), '{}')::uuid[] AS business_ids
FROM business_manager m
LEFT JOIN business_account_manager j ON j.business_manager_id = m.id
WHERE m.owner_id = $1
GROUP BY m.id
ORDER BY m.created_at ASC;

-- name: GetTeamMember :one
SELECT id, name, email, owner_id, verified, must_reset_password, created_at, updated_at
FROM business_manager WHERE id = $1 AND owner_id = $2;

-- name: GetTeamMemberBusinessIDs :many
SELECT business_id FROM business_account_manager WHERE business_manager_id = $1;

-- name: UpdateTeamMemberName :exec
UPDATE business_manager SET name = $3, updated_at = NOW() WHERE id = $1 AND owner_id = $2;

-- name: ResetTeamMemberPassword :exec
UPDATE business_manager
SET passwordhash = $3, must_reset_password = TRUE, updated_at = NOW()
WHERE id = $1 AND owner_id = $2;

-- name: DeleteTeamMember :exec
DELETE FROM business_manager WHERE id = $1 AND owner_id = $2;

-- name: AttachManagerToBusiness :exec
INSERT INTO business_account_manager (business_id, business_manager_id) VALUES ($1, $2);

-- name: DetachManagerFromBusiness :exec
DELETE FROM business_account_manager WHERE business_manager_id = $1 AND business_id = $2;

-- name: CountBusinessTeam :one
SELECT count(*) FROM business_account_manager WHERE business_id = $1;
