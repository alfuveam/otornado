-- +goose Up
-- +goose StatementBegin
ALTER TABLE templates ADD COLUMN IF NOT EXISTS version INTEGER NOT NULL DEFAULT 1;

-- Private working draft of a model, edited in the full editor.
ALTER TABLE reports ADD COLUMN IF NOT EXISTS editing_template_id UUID REFERENCES templates(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_reports_editing_template_id ON reports (editing_template_id);

CREATE TABLE IF NOT EXISTS template_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id UUID NOT NULL REFERENCES templates(id) ON DELETE CASCADE,
    version INTEGER NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    note TEXT NOT NULL DEFAULT '',
    pages JSONB NOT NULL DEFAULT '[]'::jsonb,
    skills JSONB DEFAULT '[]'::jsonb,
    document_type TEXT NOT NULL DEFAULT 'boletim',
    paper_width_mm DOUBLE PRECISION NOT NULL DEFAULT 210,
    paper_height_mm DOUBLE PRECISION NOT NULL DEFAULT 297,
    created_by_id UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_template_versions_template_version ON template_versions (template_id, version);

-- Existing templates get their current state as version 1.
INSERT INTO template_versions (template_id, version, title, description, note, pages, skills, document_type, paper_width_mm, paper_height_mm, created_by_id, created_at)
SELECT t.id, t.version, t.title, COALESCE(t.description, ''), 'Versão inicial', COALESCE(t.pages, '[]'::jsonb), COALESCE(t.skills, '[]'::jsonb),
       COALESCE(t.document_type, 'boletim'), COALESCE(t.paper_width_mm, 210), COALESCE(t.paper_height_mm, 297), t.created_by_id, t.updated_at
FROM templates t
WHERE NOT EXISTS (SELECT 1 FROM template_versions v WHERE v.template_id = t.id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS template_versions;
ALTER TABLE reports DROP COLUMN IF EXISTS editing_template_id;
ALTER TABLE templates DROP COLUMN IF EXISTS version;
-- +goose StatementEnd
