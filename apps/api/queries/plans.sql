-- name: GetPlanByID :one
SELECT * FROM plans WHERE id = ? LIMIT 1;

-- name: ListPublicPlans :many
SELECT * FROM plans
WHERE visibility = 'public'
ORDER BY created_at DESC
LIMIT ? OFFSET ?;

-- name: CountPublicPlans :one
SELECT COUNT(*) FROM plans WHERE visibility = 'public';

-- name: ListPlansByOwner :many
SELECT * FROM plans
WHERE owner_id = ?
ORDER BY created_at DESC
LIMIT ? OFFSET ?;

-- name: CountPlansByOwner :one
SELECT COUNT(*) FROM plans WHERE owner_id = ?;

-- name: CreatePlan :execresult
INSERT INTO plans (title, description, destination, start_date, end_date, budget, visibility, owner_id)
VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdatePlan :exec
UPDATE plans
SET title = ?, description = ?, destination = ?, start_date = ?, end_date = ?,
    budget = ?, visibility = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: DeletePlan :exec
DELETE FROM plans WHERE id = ?;
