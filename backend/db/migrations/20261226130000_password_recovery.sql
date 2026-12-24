-- +goose Up
-- Código de recuperação de senha enviado por e-mail: um por usuário, guardado como hash.
CREATE TABLE password_recoveries (
  user_id     uuid        PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
  code_hash   text        NOT NULL,
  attempts    integer     NOT NULL DEFAULT 0,
  created_at  timestamptz NOT NULL,
  expires_at  timestamptz NOT NULL
);
-- Tokens emitidos antes da última troca de senha deixam de valer.
ALTER TABLE users ADD COLUMN password_changed_at timestamptz;

-- +goose Down
ALTER TABLE users DROP COLUMN password_changed_at;
DROP TABLE password_recoveries;
