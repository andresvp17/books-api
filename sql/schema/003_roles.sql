-- +goose UP
CREATE TABLE IF NOT EXISTS roles (
    id UUID NOT NULL PRIMARY KEY,
    role_name TEXT NOT NULL,
    description TEXT NOT NULL,
    category_level INTEGER NOT NULL
);

-- +goose DOWN
DROP TABLE roles;
