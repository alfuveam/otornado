-- +goose Up
ALTER TABLE survey_participants ADD COLUMN IF NOT EXISTS starts_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE survey_participants DROP COLUMN IF EXISTS starts_at;
