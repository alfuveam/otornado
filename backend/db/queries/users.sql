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
INSERT INTO users (name, email, password, provider, provider_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListUsers :many
SELECT sqlc.embed(u), ARRAY(SELECT a.ability::text FROM user_access a WHERE a.user_id = u.id AND a.revoked_at IS NULL ORDER BY a.ability)::text[] AS abilities
FROM users u
ORDER BY u.created_at DESC;

-- name: ListUsersByIDs :many
SELECT * FROM users
WHERE id = ANY($1::uuid[]);

-- name: UpdateUserBlockStatus :one
UPDATE users
SET is_blocked = $2,
    hide_pdfs_when_blocked = $3,
    block_reason = $4,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: SetUserPassword :exec
UPDATE users SET password = $2, password_changed_at = NOW(), updated_at = NOW()
WHERE id = $1;

-- name: SavePasswordRecovery :execrows
-- Só troca o código depois de resend_before; com as tentativas esgotadas, só depois que ele vencer.
INSERT INTO password_recoveries AS p (user_id, code_hash, created_at, expires_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id) DO UPDATE
SET code_hash = EXCLUDED.code_hash, attempts = 0, created_at = EXCLUDED.created_at, expires_at = EXCLUDED.expires_at
WHERE p.expires_at <= EXCLUDED.created_at OR (p.attempts < sqlc.arg(max_attempts) AND p.created_at <= sqlc.arg(resend_before)::timestamptz);

-- name: TryPasswordRecovery :one
-- Conta a tentativa antes de conferir, para que pedidos em paralelo não passem do limite.
UPDATE password_recoveries SET attempts = attempts + 1
WHERE user_id = $1 AND expires_at > NOW() AND attempts < sqlc.arg(max_attempts)
RETURNING code_hash;

-- name: DeletePasswordRecovery :exec
DELETE FROM password_recoveries WHERE user_id = $1;
