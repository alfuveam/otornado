-- +goose Up
-- +goose StatementBegin
ALTER TABLE reports ADD COLUMN IF NOT EXISTS document_type VARCHAR(50) NOT NULL DEFAULT 'boletim';
ALTER TABLE reports ADD COLUMN IF NOT EXISTS paper_width_mm DOUBLE PRECISION NOT NULL DEFAULT 210;
ALTER TABLE reports ADD COLUMN IF NOT EXISTS paper_height_mm DOUBLE PRECISION NOT NULL DEFAULT 297;
ALTER TABLE templates ADD COLUMN IF NOT EXISTS document_type VARCHAR(50) NOT NULL DEFAULT 'boletim';
ALTER TABLE templates ADD COLUMN IF NOT EXISTS paper_width_mm DOUBLE PRECISION NOT NULL DEFAULT 210;
ALTER TABLE templates ADD COLUMN IF NOT EXISTS paper_height_mm DOUBLE PRECISION NOT NULL DEFAULT 297;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE templates DROP COLUMN IF EXISTS paper_height_mm;
ALTER TABLE templates DROP COLUMN IF EXISTS paper_width_mm;
ALTER TABLE templates DROP COLUMN IF EXISTS document_type;
ALTER TABLE reports DROP COLUMN IF EXISTS paper_height_mm;
ALTER TABLE reports DROP COLUMN IF EXISTS paper_width_mm;
ALTER TABLE reports DROP COLUMN IF EXISTS document_type;
-- +goose StatementEnd