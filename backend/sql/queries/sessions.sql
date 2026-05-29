-- name: CreateSession :exec
INSERT INTO sessions (id, user_id, refresh_token_hash, expires_at, created_at)
VALUES (?, ?, ?, ?, ?);

-- name: GetSessionByID :one
SELECT id, user_id, refresh_token_hash, expires_at, created_at
FROM sessions
WHERE id = ?;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE id = ?;

-- name: DeleteUserSessions :exec
DELETE FROM sessions WHERE user_id = ?;
