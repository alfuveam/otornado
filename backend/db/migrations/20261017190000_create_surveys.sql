-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS survey_templates (
    id VARCHAR(36) PRIMARY KEY,
    definition JSONB NOT NULL,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS survey_participants (
    id VARCHAR(36) PRIMARY KEY,
    code_hash VARCHAR(64) NOT NULL,
    definition JSONB NOT NULL,
    version TEXT,
    answers JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    consented_at TIMESTAMPTZ,
    submitted_at TIMESTAMPTZ,
    revoked BOOLEAN
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_survey_participants_code_hash
    ON survey_participants (code_hash);

CREATE TABLE IF NOT EXISTS survey_events (
    id VARCHAR(36) PRIMARY KEY,
    participant_id TEXT NOT NULL,
    session_id TEXT,
    kind TEXT,
    question_id TEXT,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_survey_events_participant_id
    ON survey_events (participant_id);
CREATE INDEX IF NOT EXISTS idx_survey_events_created_at
    ON survey_events (created_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS survey_events;
DROP TABLE IF EXISTS survey_participants;
DROP TABLE IF EXISTS survey_templates;
-- +goose StatementEnd
