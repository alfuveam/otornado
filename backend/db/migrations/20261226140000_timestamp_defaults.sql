-- +goose Up
-- O banco de produção foi criado antes destas migrations, sem DEFAULT nas datas. Os
-- INSERTs não as enviam: a linha saía com NULL e criar relatório respondia 500.
-- Onde o DEFAULT já existe, nada muda.
ALTER TABLE reports
  ALTER COLUMN created_at SET DEFAULT now(),
  ALTER COLUMN updated_at SET DEFAULT now();
ALTER TABLE report_pages
  ALTER COLUMN created_at SET DEFAULT now(),
  ALTER COLUMN updated_at SET DEFAULT now();
ALTER TABLE templates
  ALTER COLUMN created_at SET DEFAULT now(),
  ALTER COLUMN updated_at SET DEFAULT now();
ALTER TABLE users
  ALTER COLUMN created_at SET DEFAULT now(),
  ALTER COLUMN updated_at SET DEFAULT now();

-- +goose Down
-- Nada a desfazer: as migrations anteriores já definem estes DEFAULTs.
SELECT 1;
