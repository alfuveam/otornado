-- +goose Up
-- +goose StatementBegin
-- Cada documento/modelo pode ter uma versão por idioma: as páginas guardam o
-- idioma a que pertencem e título/descrição de cada versão ficam em translations.
ALTER TABLE report_pages ADD COLUMN IF NOT EXISTS language VARCHAR(10) NOT NULL DEFAULT 'pt-BR';
UPDATE report_pages rp SET language = r.language FROM reports r WHERE r.id = rp.report_id AND rp.language <> r.language;
CREATE INDEX IF NOT EXISTS idx_report_pages_language ON report_pages (language);
ALTER TABLE reports ADD COLUMN IF NOT EXISTS translations JSONB;
ALTER TABLE templates ADD COLUMN IF NOT EXISTS translations JSONB;
ALTER TABLE template_versions ADD COLUMN IF NOT EXISTS translations JSONB;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE template_versions DROP COLUMN IF EXISTS translations;
ALTER TABLE templates DROP COLUMN IF EXISTS translations;
ALTER TABLE reports DROP COLUMN IF EXISTS translations;
DROP INDEX IF EXISTS idx_report_pages_language;
ALTER TABLE report_pages DROP COLUMN IF EXISTS language;
-- +goose StatementEnd
