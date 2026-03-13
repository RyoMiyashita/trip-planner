-- name: GetGroupByID :one
SELECT * FROM trip_groups WHERE id = ? LIMIT 1;

-- name: ListGroupsByMemberUserID :many
SELECT tg.* FROM trip_groups tg
INNER JOIN group_members gm ON gm.group_id = tg.id
WHERE gm.user_id = ?
ORDER BY tg.created_at DESC;

-- name: CreateGroup :execresult
INSERT INTO trip_groups (name, description, plan_id, owner_id)
VALUES (?, ?, ?, ?);

-- name: GetGroupMember :one
SELECT * FROM group_members WHERE group_id = ? AND user_id = ? LIMIT 1;

-- name: ListGroupMembers :many
SELECT * FROM group_members WHERE group_id = ? ORDER BY joined_at ASC;

-- name: AddGroupMember :exec
INSERT INTO group_members (group_id, user_id, role)
VALUES (?, ?, ?);

-- name: RemoveGroupMember :exec
DELETE FROM group_members WHERE group_id = ? AND user_id = ?;

-- name: IsGroupMember :one
SELECT COUNT(*) FROM group_members WHERE group_id = ? AND user_id = ?;
