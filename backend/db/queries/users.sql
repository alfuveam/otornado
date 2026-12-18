-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1
LIMIT 1;

-- name: GetUserByProvider :one
SELECT * FROM users
WHERE provider = $1 AND provider_id = $2
LIMIT 1;

-- name: GetLocalUserByEmail :one
SELECT * FROM users
WHERE lower(email) = $1 AND provider = 'local'
LIMIT 1;

-- name: CountUsersByLowerEmail :one
SELECT COUNT(*) FROM users
WHERE lower(email) = $1;

-- name: CreateUser :one
INSERT INTO users (name, email, password, role, provider, provider_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: ListUsers :many
SELECT * FROM users
ORDER BY created_at DESC;

-- name: ListUsersByIDs :many
SELECT * FROM users
WHERE id = ANY($1::uuid[]);

-- name: UpdateUserRole :one
UPDATE users
SET role = $2, updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateUserBlockStatus :one
UPDATE users
SET is_blocked = $2,
    hide_pdfs_when_blocked = $3,
    block_reason = $4,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

