-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS report_pages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    report_id UUID NOT NULL REFERENCES reports(id) ON DELETE CASCADE,
    title TEXT NOT NULL DEFAULT '',
    content TEXT NOT NULL DEFAULT '',
    page_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Migrate existing report text into the first page
INSERT INTO report_pages (report_id, title, content, page_order, created_at, updated_at)
SELECT id, 'Página 1', '', 0, created_at, NOW() FROM reports;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS report_pages;
-- +goose StatementEnd
