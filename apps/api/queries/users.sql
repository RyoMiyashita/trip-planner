-- name: GetUserByID :one
SELECT * FROM users WHERE id = ? LIMIT 1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = ? LIMIT 1;

-- name: CreateUser :execresult
INSERT INTO users (name, email, password_hash)
VALUES (?, ?, ?);

-- name: ListUsersByIDs :many
SELECT * FROM users WHERE id IN (sqlc.slice(ids));
