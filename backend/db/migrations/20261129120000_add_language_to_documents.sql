-- +goose Up
-- +goose StatementBegin
-- Idioma em que o documento/modelo foi escrito (pt-BR, en ou es). Tudo o que
-- já existe foi escrito em português.
ALTER TABLE reports ADD COLUMN IF NOT EXISTS language VARCHAR(10) NOT NULL DEFAULT 'pt-BR';
ALTER TABLE templates ADD COLUMN IF NOT EXISTS language VARCHAR(10) NOT NULL DEFAULT 'pt-BR';
ALTER TABLE template_versions ADD COLUMN IF NOT EXISTS language VARCHAR(10) NOT NULL DEFAULT 'pt-BR';
CREATE INDEX IF NOT EXISTS idx_templates_language ON templates (language);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_templates_language;
ALTER TABLE template_versions DROP COLUMN IF EXISTS language;
ALTER TABLE templates DROP COLUMN IF EXISTS language;
ALTER TABLE reports DROP COLUMN IF EXISTS language;
-- +goose StatementEnd
