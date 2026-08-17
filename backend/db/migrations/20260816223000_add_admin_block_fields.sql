-- +goose Up
-- +goose StatementBegin
ALTER TABLE users 
ADD COLUMN IF NOT EXISTS is_blocked BOOLEAN DEFAULT FALSE,
ADD COLUMN IF NOT EXISTS block_reason TEXT DEFAULT '',
ADD COLUMN IF NOT EXISTS hide_pdfs_when_blocked BOOLEAN DEFAULT FALSE;

ALTER TABLE reports
ADD COLUMN IF NOT EXISTS is_blocked BOOLEAN DEFAULT FALSE,
ADD COLUMN IF NOT EXISTS block_reason TEXT DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE reports
DROP COLUMN IF EXISTS block_reason,
DROP COLUMN IF EXISTS is_blocked;

ALTER TABLE users
DROP COLUMN IF EXISTS hide_pdfs_when_blocked,
DROP COLUMN IF EXISTS block_reason,
DROP COLUMN IF EXISTS is_blocked;
-- +goose StatementEnd
