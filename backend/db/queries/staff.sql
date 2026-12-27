-- name: LockStaffAccess :exec
SELECT pg_advisory_xact_lock(727403);

-- name: ActiveAbilities :many
SELECT ability FROM user_access WHERE user_id = $1 AND revoked_at IS NULL ORDER BY ability;

-- Quem está bloqueado não tem acesso nenhum.
-- name: ActingAbilities :many
SELECT a.ability FROM user_access a JOIN users u ON u.id = a.user_id
WHERE a.user_id = $1 AND a.revoked_at IS NULL AND NOT COALESCE(u.is_blocked, FALSE)
ORDER BY a.ability;

-- name: GrantAbility :exec
INSERT INTO user_access (user_id, ability, granted_by) VALUES ($1, $2, $3);

-- name: RevokeAbility :exec
UPDATE user_access SET revoked_at = NOW(), revoked_by = $1 WHERE user_id = $2 AND ability = $3 AND revoked_at IS NULL;

-- name: StaffMembers :many
SELECT u.id, u.name, u.email, array_agg(a.ability::text ORDER BY a.ability)::text[] AS abilities, MIN(a.granted_at)::timestamptz AS since,
  (SELECT COUNT(*) FROM staff_changes c WHERE c.actor_id = u.id AND c.can_undo AND c.undone_at IS NULL) AS changes
FROM user_access a JOIN users u ON u.id = a.user_id
WHERE a.revoked_at IS NULL
GROUP BY u.id ORDER BY u.name;

-- Leituras do histórico: os campos que a equipe altera, com a linha travada até o fim da transação.
-- name: SnapshotUserBlock :one
SELECT name, jsonb_build_object('is_blocked', COALESCE(is_blocked, FALSE), 'block_reason', COALESCE(block_reason, ''),
  'hide_pdfs_when_blocked', COALESCE(hide_pdfs_when_blocked, FALSE))::jsonb AS data
FROM users WHERE id = $1 FOR UPDATE;

-- name: SnapshotReportBlock :one
SELECT title, jsonb_build_object('is_blocked', COALESCE(is_blocked, FALSE), 'block_reason', COALESCE(block_reason, ''))::jsonb AS data
FROM reports WHERE id = $1 FOR UPDATE;

-- name: SnapshotSurveyTemplate :one
SELECT COALESCE(t.definition->>'title', '')::text AS title, jsonb_build_object('definition', t.definition, 'archived', t.archived,
  'version', (SELECT a.version FROM survey_accesses a WHERE a.template_id = t.id))::jsonb AS data
FROM survey_templates t WHERE t.id = $1 FOR UPDATE;

-- name: SnapshotSurveyAccess :one
SELECT COALESCE(definition->>'title', '')::text AS title, jsonb_build_object(
  'starts_at', to_char(starts_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"'), 'expires_at', to_char(expires_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),
  'revoked', COALESCE(revoked, FALSE))::jsonb AS data
FROM survey_accesses WHERE id = $1 FOR UPDATE;

-- name: ArchiveSurveyTemplate :exec
UPDATE survey_templates SET archived = $2, updated_at = NOW() WHERE id = $1;

-- name: SetSurveyAccessPeriod :exec
UPDATE survey_accesses SET starts_at = $2, expires_at = $3, revoked = $4 WHERE id = $1;

-- name: InsertStaffChange :one
INSERT INTO staff_changes (actor_id, actor_name, action, entity, entity_id, label, before_data, after_data, can_undo, undo_of)
SELECT u.id, u.name, sqlc.arg(action), sqlc.arg(entity), sqlc.arg(entity_id), LEFT(sqlc.arg(label)::text, 255), sqlc.arg(before_data), sqlc.arg(after_data), sqlc.arg(can_undo), sqlc.narg(undo_of)
FROM users u WHERE u.id = sqlc.arg(actor_id)
RETURNING id, actor_name;

-- name: ListStaffChanges :many
SELECT c.*, COALESCE(u.name, '')::text AS undone_by_name, COUNT(*) OVER () AS total
FROM staff_changes c LEFT JOIN users u ON u.id = c.undone_by
WHERE (sqlc.narg(actor)::uuid IS NULL OR c.actor_id = sqlc.narg(actor)::uuid)
  AND (sqlc.narg(from_at)::timestamptz IS NULL OR c.created_at >= sqlc.narg(from_at)::timestamptz)
  AND (sqlc.narg(to_at)::timestamptz IS NULL OR c.created_at < sqlc.narg(to_at)::timestamptz)
ORDER BY c.id DESC LIMIT 20 OFFSET sqlc.arg(off);

-- name: LockStaffChange :one
SELECT * FROM staff_changes WHERE id = $1 FOR UPDATE;

-- name: NextStaffChangeToUndo :one
SELECT id FROM staff_changes
WHERE actor_id = sqlc.arg(actor)::uuid AND id < sqlc.arg(before_id)::bigint AND can_undo AND undone_at IS NULL
  AND (sqlc.narg(from_at)::timestamptz IS NULL OR created_at >= sqlc.narg(from_at)::timestamptz)
  AND (sqlc.narg(to_at)::timestamptz IS NULL OR created_at < sqlc.narg(to_at)::timestamptz)
ORDER BY id DESC LIMIT 1;

-- name: LastStaffChange :one
SELECT COALESCE(MAX(id), 0)::bigint AS id FROM staff_changes;

-- name: SetStaffChangeUndone :exec
UPDATE staff_changes SET undone_at = NOW(), undone_by = $2 WHERE id = $1;

-- name: ClearStaffChangeUndone :exec
UPDATE staff_changes SET undone_at = NULL, undone_by = NULL WHERE id = $1;
