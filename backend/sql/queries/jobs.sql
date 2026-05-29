-- name: GetJobByID :one
SELECT id, stack_id, type, status, progress, phase, message, error, log, started_at, finished_at
FROM jobs
WHERE id = ?;

-- name: ListJobsByStatus :many
SELECT id, stack_id, type, status, progress, phase, message, error, log, started_at, finished_at
FROM jobs
WHERE status IN (sqlc.slice('statuses'))
ORDER BY started_at DESC
LIMIT ?;

-- name: CreateJob :exec
INSERT INTO jobs (id, stack_id, type, status, progress, phase, message, error, log, started_at, finished_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateJob :exec
UPDATE jobs
SET status = ?, progress = ?, phase = ?, message = ?, error = ?, log = ?, finished_at = ?
WHERE id = ?;
