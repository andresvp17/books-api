-- +goose UP
CREATE TABLE IF NOT EXISTS books (
    id UUID NOT NULL PRIMARY KEY,
    author TEXT NOT NULL,
    isbn TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    first_publish_year INTEGER NOT NULL,
    user_id UUID NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users (id)
);

-- +goose DOWN
DROP TABLE IF EXISTS books;
