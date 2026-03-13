-- name: GetScheduleItemByID :one
SELECT * FROM schedule_items WHERE id = ? LIMIT 1;

-- name: ListScheduleItemsByGroupID :many
SELECT * FROM schedule_items
WHERE group_id = ?
ORDER BY start_time ASC;

-- name: CreateScheduleItem :execresult
INSERT INTO schedule_items (group_id, title, description, location, start_time, end_time, type, created_by)
VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateScheduleItem :exec
UPDATE schedule_items
SET title = ?, description = ?, location = ?, start_time = ?, end_time = ?, type = ?
WHERE id = ?;

-- name: DeleteScheduleItem :exec
DELETE FROM schedule_items WHERE id = ?;
