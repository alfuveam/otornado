-- +goose Up
-- +goose StatementBegin
ALTER TABLE users 
ADD COLUMN provider VARCHAR(50) DEFAULT '',
ADD COLUMN provider_id VARCHAR(255) DEFAULT '';

ALTER TABLE reports
ADD COLUMN is_public BOOLEAN DEFAULT FALSE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE reports
DROP COLUMN is_public;

ALTER TABLE users
DROP COLUMN provider_id,
DROP COLUMN provider;
-- +goose StatementEnd
