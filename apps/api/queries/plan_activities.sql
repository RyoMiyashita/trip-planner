-- name: GetPlanActivityByID :one
SELECT * FROM plan_activities WHERE id = ? LIMIT 1;

-- name: ListPlanActivitiesByPlanID :many
SELECT * FROM plan_activities
WHERE plan_id = ?
ORDER BY date ASC, sort_order ASC, start_time ASC;

-- name: ListPlanActivitiesByPlanIDAndDate :many
SELECT * FROM plan_activities
WHERE plan_id = ? AND date = ?
ORDER BY sort_order ASC, start_time ASC;

-- name: CreatePlanActivity :execresult
INSERT INTO plan_activities (plan_id, date, start_time, end_time, title, description, location, category, sort_order, estimated_cost, memo, created_by)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdatePlanActivity :exec
UPDATE plan_activities
SET date = ?, start_time = ?, end_time = ?, title = ?, description = ?, location = ?, category = ?, sort_order = ?, estimated_cost = ?, memo = ?
WHERE id = ?;

-- name: DeletePlanActivity :exec
DELETE FROM plan_activities WHERE id = ?;
