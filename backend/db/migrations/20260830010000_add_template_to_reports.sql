-- +goose Up
-- +goose StatementBegin
ALTER TABLE reports ADD COLUMN IF NOT EXISTS template_id UUID REFERENCES templates(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_reports_template_id ON reports(template_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_reports_template_id;
ALTER TABLE reports DROP COLUMN IF EXISTS template_id;
-- +goose StatementEnd