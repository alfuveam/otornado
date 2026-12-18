-- name: ListSurveyTemplates :many
SELECT * FROM survey_templates
ORDER BY updated_at DESC;

-- name: GetSurveyTemplateForUpdate :one
SELECT * FROM survey_templates
WHERE id = $1
FOR UPDATE;

-- name: CreateSurveyTemplate :one
INSERT INTO survey_templates (id, definition, created_at, updated_at)
VALUES ($1, $2, NOW(), NOW())
RETURNING *;

-- name: UpdateSurveyTemplate :one
UPDATE survey_templates
SET definition = $2, updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteSurveyTemplate :execrows
DELETE FROM survey_templates
WHERE id = $1;

-- name: ListSurveyAccesses :many
SELECT * FROM survey_accesses
ORDER BY created_at DESC;

-- name: ListSurveyAccessesForExport :many
SELECT * FROM survey_accesses
ORDER BY created_at, id;

-- name: GetSurveyAccessByID :one
SELECT * FROM survey_accesses
WHERE id = $1
LIMIT 1;

-- name: GetSurveyAccessByTemplateIDForUpdate :one
SELECT * FROM survey_accesses
WHERE template_id = $1
FOR UPDATE;

-- name: GetSurveyAccessByCodeForUpdate :one
SELECT * FROM survey_accesses
WHERE code = $1
FOR UPDATE;

-- name: UpsertSurveyAccess :one
INSERT INTO survey_accesses (
    id, template_id, code, definition, version, starts_at, expires_at, revoked, created_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
ON CONFLICT (id) DO UPDATE SET
    starts_at = EXCLUDED.starts_at,
    expires_at = EXCLUDED.expires_at,
    revoked = EXCLUDED.revoked
RETURNING *;

-- name: UpdateSurveyAccessDefinitionByTemplateID :exec
UPDATE survey_accesses
SET definition = $2, version = $3
WHERE template_id = $1;

-- name: RevokeSurveyAccess :execrows
UPDATE survey_accesses
SET revoked = TRUE
WHERE id = $1;

-- name: ListSurveyParticipants :many
SELECT * FROM survey_participants
ORDER BY created_at DESC;

-- name: ListSurveyParticipantsForExport :many
SELECT * FROM survey_participants
ORDER BY created_at, id;

-- name: ListSurveyParticipantsForResults :many
SELECT version, definition, answers, consented_at, submitted_at
FROM survey_participants
WHERE survey_id = $1
ORDER BY created_at, id;

-- name: GetSurveyParticipantForUpdate :one
SELECT * FROM survey_participants
WHERE code_hash = $1 AND survey_id = $2
FOR UPDATE;

-- name: CreateSurveyParticipant :one
INSERT INTO survey_participants (
    id, survey_id, fingerprint, code_hash, definition, version, answers,
    created_at, starts_at, expires_at, consented_at, submitted_at, revoked
)
VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), $8, $9, $10, $11, $12)
RETURNING *;

-- name: UpdateSurveyParticipant :one
UPDATE survey_participants
SET fingerprint = $2,
    answers = $3,
    consented_at = $4,
    submitted_at = $5,
    revoked = $6
WHERE id = $1
RETURNING *;

-- name: GetSurveyEventByID :one
SELECT * FROM survey_events
WHERE id = $1
LIMIT 1;

-- name: CreateSurveyEvent :one
INSERT INTO survey_events (id, participant_id, session_id, kind, question_id, payload, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: ListSurveyEventsForExport :many
SELECT * FROM survey_events
ORDER BY created_at, id;

