-- name: GetStackByID :one
SELECT id, slug, name, source, catalog_id, subdomain, status, compose_path, metadata, created_at, updated_at
FROM stacks
WHERE id = ?;

-- name: GetStackBySubdomain :one
SELECT id, slug, name, source, catalog_id, subdomain, status, compose_path, metadata, created_at, updated_at
FROM stacks
WHERE subdomain = ?;

-- name: ListStacks :many
SELECT id, slug, name, source, catalog_id, subdomain, status, compose_path, metadata, created_at, updated_at
FROM stacks
ORDER BY created_at DESC;

-- name: CreateStack :exec
INSERT INTO stacks (id, slug, name, source, catalog_id, subdomain, status, compose_path, metadata, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateStackStatus :exec
UPDATE stacks SET status = ?, updated_at = ? WHERE id = ?;
