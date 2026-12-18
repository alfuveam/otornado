-- name: GetLatestElNinoIndex :one
SELECT * FROM el_nino_indices
ORDER BY date DESC
LIMIT 1;

-- name: ListElNinoIndices :many
SELECT * FROM el_nino_indices
ORDER BY date DESC
LIMIT $1;

-- name: CountElNinoIndices :one
SELECT COUNT(*) FROM el_nino_indices;

-- name: GetElNinoIndexByDate :one
SELECT * FROM el_nino_indices
WHERE date = $1
LIMIT 1;

-- name: CreateElNinoIndex :one
INSERT INTO el_nino_indices (
    date, nino12, nino3, nino34, nino4, oni, soi,
    status, intensity, trend, summary, source
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING *;

-- name: UpdateElNinoIndexONI :exec
UPDATE el_nino_indices
SET oni = $2, updated_at = NOW()
WHERE id = $1;

-- name: CountElNinoNews :one
SELECT COUNT(*) FROM el_nino_news;

-- name: ListElNinoNews :many
SELECT * FROM el_nino_news
WHERE (sqlc.narg('category')::text IS NULL OR sqlc.narg('category')::text = '' OR category = sqlc.narg('category')::text)
  AND (sqlc.narg('region')::text IS NULL OR sqlc.narg('region')::text = '' OR region = sqlc.narg('region')::text OR region = 'Brasil')
ORDER BY published_at DESC
LIMIT $1;

-- name: GetElNinoNewsByURL :one
SELECT * FROM el_nino_news
WHERE url = $1
LIMIT 1;

-- name: CreateElNinoNews :one
INSERT INTO el_nino_news (
    title, summary, content, url, source, category, region, image_url, published_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

