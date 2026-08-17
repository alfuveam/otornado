-- +goose Up
-- +goose StatementBegin
ALTER TABLE users ALTER COLUMN role DROP DEFAULT;

ALTER TABLE users 
ALTER COLUMN role TYPE INTEGER USING (
    CASE 
        WHEN role = 'admin' OR role = '3' THEN 3
        WHEN role = 'community_manager' OR role = '2' THEN 2
        ELSE 1
    END
);

ALTER TABLE users ALTER COLUMN role SET DEFAULT 1;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE users ALTER COLUMN role DROP DEFAULT;

ALTER TABLE users
ALTER COLUMN role TYPE VARCHAR(50) USING (
    CASE
        WHEN role = 3 THEN 'admin'
        WHEN role = 2 THEN 'community_manager'
        ELSE 'user'
    END
);

ALTER TABLE users ALTER COLUMN role SET DEFAULT 'user';
-- +goose StatementEnd
