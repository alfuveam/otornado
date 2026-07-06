-- +goose Up
-- +goose StatementBegin
ALTER TABLE reports ADD COLUMN IF NOT EXISTS created_by_id UUID REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE reports DROP COLUMN IF EXISTS created_by;
ALTER TABLE reports DROP COLUMN IF EXISTS edited_by;

CREATE TABLE IF NOT EXISTS report_editors (
    report_id UUID NOT NULL REFERENCES reports(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (report_id, user_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS report_editors;
ALTER TABLE reports ADD COLUMN created_by VARCHAR(255);
ALTER TABLE reports ADD COLUMN edited_by JSONB;
ALTER TABLE reports DROP COLUMN created_by_id;
-- +goose StatementEnd
