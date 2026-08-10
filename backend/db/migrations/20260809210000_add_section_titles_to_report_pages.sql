-- +goose Up
-- +goose StatementBegin
ALTER TABLE report_pages ADD COLUMN IF NOT EXISTS section_title TEXT NOT NULL DEFAULT '';
ALTER TABLE report_pages ADD COLUMN IF NOT EXISTS sub_section_title TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE report_pages DROP COLUMN IF EXISTS section_title;
ALTER TABLE report_pages DROP COLUMN IF EXISTS sub_section_title;
-- +goose StatementEnd
