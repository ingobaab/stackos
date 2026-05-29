-- name: CountUsers :one
SELECT COUNT(*) AS count FROM users;

-- name: GetUserByEmail :one
SELECT id, email, password_hash, name, role, created_at
FROM users
WHERE email = ?;

-- name: GetUserByID :one
SELECT id, email, password_hash, name, role, created_at
FROM users
WHERE id = ?;

-- name: CreateUser :exec
INSERT INTO users (id, email, password_hash, name, role, created_at)
VALUES (?, ?, ?, ?, ?, ?);
