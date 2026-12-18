-- name: CreateReport :one
INSERT INTO reports (
    title, description, publish_text, is_public, template_id, editing_template_id,
    document_type, language, paper_width_mm, paper_height_mm, created_by_id,
    custom_skills, translations
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING *;

-- name: GetReportByID :one
SELECT * FROM reports
WHERE id = $1
LIMIT 1;

-- name: ListPublicReports :many
SELECT r.*
FROM reports r
LEFT JOIN users u ON u.id = r.created_by_id
WHERE r.is_public = TRUE
  AND COALESCE(r.is_blocked, FALSE) = FALSE
  AND (COALESCE(u.is_blocked, FALSE) = FALSE OR COALESCE(u.hide_pdfs_when_blocked, FALSE) = FALSE)
  AND (
    sqlc.narg('q')::text IS NULL OR sqlc.narg('q')::text = '' OR (
      LOWER(r.title) LIKE sqlc.narg('q')::text
      OR LOWER(COALESCE(r.description, '')) LIKE sqlc.narg('q')::text
      OR LOWER(COALESCE(r.publish_text, '')) LIKE sqlc.narg('q')::text
      OR EXISTS (
        SELECT 1 FROM users author
        WHERE author.id = r.created_by_id
          AND LOWER(author.name) LIKE sqlc.narg('q')::text
      )
      OR EXISTS (
        SELECT 1 FROM report_pages rp
        WHERE rp.report_id = r.id AND (
          LOWER(rp.title) LIKE sqlc.narg('q')::text
          OR LOWER(rp.section_title) LIKE sqlc.narg('q')::text
          OR LOWER(rp.sub_section_title) LIKE sqlc.narg('q')::text
          OR LOWER(regexp_replace(rp.content, '<[^>]*>', ' ', 'g')) LIKE sqlc.narg('q')::text
        )
      )
    )
  )
ORDER BY r.created_at DESC;

-- name: ListMyReports :many
SELECT r.*
FROM reports r
WHERE r.created_by_id = $1
   OR EXISTS (
     SELECT 1 FROM report_editors re
     WHERE re.report_id = r.id AND re.user_id = $1
   )
ORDER BY r.created_at DESC;

-- name: ListAdminReports :many
SELECT * FROM reports
ORDER BY created_at DESC;

-- name: IsReportEditor :one
SELECT COUNT(*) FROM report_editors
WHERE report_id = $1 AND user_id = $2;

-- name: UpdateReport :one
UPDATE reports
SET title = $2,
    description = $3,
    publish_text = $4,
    is_public = $5,
    document_type = $6,
    language = $7,
    paper_width_mm = $8,
    paper_height_mm = $9,
    custom_skills = $10,
    translations = $11,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateReportBlockStatus :one
UPDATE reports
SET is_blocked = $2,
    block_reason = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: ClearEditingTemplateID :exec
UPDATE reports
SET editing_template_id = NULL, updated_at = NOW()
WHERE editing_template_id = $1;

-- name: FindTemplateDraft :one
SELECT * FROM reports
WHERE editing_template_id = $1 AND created_by_id = $2
ORDER BY updated_at DESC
LIMIT 1;

-- name: DeleteReport :exec
DELETE FROM reports
WHERE id = $1;

-- name: ListReportPagesByReportID :many
SELECT * FROM report_pages
WHERE report_id = $1
ORDER BY page_order ASC;

-- name: ListReportPagesByReportIDs :many
SELECT * FROM report_pages
WHERE report_id = ANY($1::uuid[])
ORDER BY page_order ASC;

-- name: CreateReportPage :one
INSERT INTO report_pages (report_id, title, section_title, sub_section_title, language, content, page_order)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: UpsertReportPage :one
INSERT INTO report_pages (id, report_id, title, section_title, sub_section_title, language, content, page_order, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
ON CONFLICT (id) DO UPDATE SET
    title = EXCLUDED.title,
    section_title = EXCLUDED.section_title,
    sub_section_title = EXCLUDED.sub_section_title,
    language = EXCLUDED.language,
    content = EXCLUDED.content,
    page_order = EXCLUDED.page_order,
    updated_at = NOW()
RETURNING *;

-- name: DeleteReportPagesByReportID :exec
DELETE FROM report_pages
WHERE report_id = $1;

-- name: DeleteReportPagesNotIn :exec
DELETE FROM report_pages
WHERE report_id = $1 AND NOT (id = ANY($2::uuid[]));

