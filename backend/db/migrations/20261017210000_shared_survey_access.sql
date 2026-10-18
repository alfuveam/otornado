-- +goose Up
CREATE TABLE IF NOT EXISTS survey_accesses (
 id VARCHAR(36) PRIMARY KEY,
 template_id TEXT NOT NULL,
 code VARCHAR(48) NOT NULL,
 definition JSONB NOT NULL,
 version TEXT,
 starts_at TIMESTAMPTZ,
 expires_at TIMESTAMPTZ,
 revoked BOOLEAN,
 created_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_survey_accesses_template_id ON survey_accesses(template_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_survey_accesses_code ON survey_accesses(code);
ALTER TABLE survey_participants ADD COLUMN IF NOT EXISTS survey_id TEXT;
ALTER TABLE survey_participants ADD COLUMN IF NOT EXISTS fingerprint VARCHAR(64);
CREATE INDEX IF NOT EXISTS idx_survey_participants_survey_id ON survey_participants(survey_id);
CREATE INDEX IF NOT EXISTS idx_survey_participants_fingerprint ON survey_participants(fingerprint);

-- +goose Down
DROP INDEX IF EXISTS idx_survey_participants_fingerprint;
DROP INDEX IF EXISTS idx_survey_participants_survey_id;
ALTER TABLE survey_participants DROP COLUMN IF EXISTS fingerprint;
ALTER TABLE survey_participants DROP COLUMN IF EXISTS survey_id;
DROP TABLE IF EXISTS survey_accesses;
