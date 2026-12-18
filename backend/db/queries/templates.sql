-- name: ListTemplates :many
SELECT * FROM templates
WHERE (
  sqlc.narg('language')::text IS NULL OR sqlc.narg('language')::text = ''
  OR language = sqlc.narg('language')::text
  OR pages @> sqlc.narg('language_json')::jsonb
)
AND (
  sqlc.narg('q')::text IS NULL OR sqlc.narg('q')::text = ''
  OR LOWER(title) LIKE sqlc.narg('q')::text
  OR LOWER(description) LIKE sqlc.narg('q')::text
  OR LOWER(search_text) LIKE sqlc.narg('q')::text
)
ORDER BY created_at DESC;

-- name: GetTemplateByID :one
SELECT * FROM templates
WHERE id = $1
LIMIT 1;

-- name: ListTemplatesByIDs :many
SELECT * FROM templates
WHERE id = ANY($1::uuid[]);

-- name: ListSourceTemplatesByReportIDs :many
SELECT id, title, version, updated_at, source_report_id
FROM templates
WHERE source_report_id = ANY($1::uuid[])
ORDER BY updated_at DESC;

-- name: CreateTemplate :one
INSERT INTO templates (
    title, description, search_text, source_report_id, created_by_id,
    pages, skills, translations, document_type, language,
    paper_width_mm, paper_height_mm, version
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING *;

-- name: UpdateTemplate :one
UPDATE templates
SET title = $2,
    description = $3,
    search_text = $4,
    source_report_id = $5,
    pages = $6,
    skills = $7,
    translations = $8,
    document_type = $9,
    language = $10,
    paper_width_mm = $11,
    paper_height_mm = $12,
    version = $13,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateTemplateSourceReportID :exec
UPDATE templates
SET source_report_id = $2, updated_at = NOW()
WHERE id = $1;

-- name: DeleteTemplate :exec
DELETE FROM templates
WHERE id = $1;

-- name: CountTemplateVersions :one
SELECT COUNT(*) FROM template_versions
WHERE template_id = $1;

-- name: MaxTemplateVersion :one
SELECT COALESCE(MAX(version), 0)::integer AS max_version
FROM template_versions
WHERE template_id = $1;

-- name: CreateTemplateVersion :one
INSERT INTO template_versions (
    template_id, version, title, description, note,
    pages, skills, translations, document_type, language,
    paper_width_mm, paper_height_mm, created_by_id, created_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
RETURNING *;

-- name: ListTemplateVersions :many
SELECT * FROM template_versions
WHERE template_id = $1
ORDER BY version DESC;

-- name: GetTemplateVersion :one
SELECT * FROM template_versions
WHERE template_id = $1 AND version = $2
LIMIT 1;

-- name: DeleteTemplateVersionsByTemplateID :exec
DELETE FROM template_versions
WHERE template_id = $1;

