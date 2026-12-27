-- +goose Up
-- Acessos da equipe (internal/handlers/staff.go). Uma linha por acesso; quem não tem linha ativa é usuário comum.
-- Nada é apagado: revogar preenche revoked_at. users.role deixou de ser lido.
CREATE TABLE IF NOT EXISTS user_access (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    ability VARCHAR(16) NOT NULL CHECK (ability IN ('owner', 'admin', 'moderation', 'content', 'auditor')),
    granted_by UUID REFERENCES users(id) ON DELETE SET NULL,
    granted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_by UUID REFERENCES users(id) ON DELETE SET NULL,
    revoked_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS user_access_active ON user_access (user_id, ability) WHERE revoked_at IS NULL;

-- Administradores (3) viram donos; community managers (2) seguem com usuários e relatórios.
INSERT INTO user_access (user_id, ability)
SELECT id, CASE WHEN role = 3 THEN 'owner' ELSE 'moderation' END FROM users WHERE role IN (2, 3)
ON CONFLICT DO NOTHING;

-- Uma linha por alteração da equipe (internal/handlers/staff_changes.go), só com os campos que mudaram.
CREATE TABLE IF NOT EXISTS staff_changes (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    actor_id UUID REFERENCES users(id) ON DELETE SET NULL,
    actor_name VARCHAR(255) NOT NULL,
    action VARCHAR(40) NOT NULL,
    entity VARCHAR(24) NOT NULL,
    entity_id VARCHAR(36) NOT NULL,
    label VARCHAR(255) NOT NULL DEFAULT '',
    before_data JSONB NOT NULL DEFAULT '{}',
    after_data JSONB NOT NULL DEFAULT '{}',
    can_undo BOOLEAN NOT NULL,
    undo_of BIGINT REFERENCES staff_changes(id),
    undone_at TIMESTAMPTZ,
    undone_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX IF NOT EXISTS staff_changes_actor ON staff_changes (actor_id, id DESC);

-- Excluir um questionário passa a arquivar, para poder desfazer.
ALTER TABLE survey_templates ADD COLUMN IF NOT EXISTS archived BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
DELETE FROM survey_templates WHERE archived;
ALTER TABLE survey_templates DROP COLUMN IF EXISTS archived;
DROP TABLE IF EXISTS staff_changes;
DROP TABLE IF EXISTS user_access;
