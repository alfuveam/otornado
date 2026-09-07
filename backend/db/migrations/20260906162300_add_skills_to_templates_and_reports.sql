-- +goose Up
-- +goose StatementBegin
ALTER TABLE templates ADD COLUMN IF NOT EXISTS skills JSONB DEFAULT '[]'::jsonb;
ALTER TABLE reports ADD COLUMN IF NOT EXISTS custom_skills JSONB DEFAULT '[]'::jsonb;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE reports DROP COLUMN IF EXISTS custom_skills;
ALTER TABLE templates DROP COLUMN IF EXISTS skills;
-- +goose StatementEnd
