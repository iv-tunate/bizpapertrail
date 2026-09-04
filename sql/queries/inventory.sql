-- name: AddItemsToInventory :copyfrom
INSERT INTO inventory(name, price, business_id, user_id)
VALUES($1, $2, $3, $4);

-- name: GetInventoryItems :many
SELECT * FROM inventory
WHERE business_id = $1 AND user_id = $2;

-- name: GetInventoryItemById :one
SELECT * FROM inventory
WHERE id = $1 AND business_id = $2 AND user_id = $3;

-- name: UpdateInventoryItem :exec
UPDATE inventory
SET 
    name = COALESCE($2, name),
    price = COALESCE($3, price),
    updated_at = now()
WHERE id = $1 AND business_id = $4 AND user_id = $5;

-- name: DeleteInventoryItem :exec
DELETE FROM inventory
WHERE id = $1 AND business_id = $2 AND user_id = $3;