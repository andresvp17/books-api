-- name: CreateBook :exec
INSERT INTO books (
    id, author, isbn, title, first_publish_year, created_at, updated_at, user_id
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING *;

-- name: UpdateBook :exec
UPDATE books
SET
    author = sqlc.arg('author'),
    title = sqlc.arg('title'),
    updated_at = sqlc.arg('updated_at')
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: GetBookByIsbn :one
SELECT * FROM books
WHERE isbn = $1::TEXT;

-- name: GetBooksByUserID :many
SELECT * FROM books
WHERE user_id = $1::UUID;

-- name: GetByName :many
SELECT * FROM books
WHERE title ILIKE $1::TEXT || '%';

-- name: GetBookByID :one
SELECT * FROM books
WHERE id = $1::UUID;

-- name: DeleteBook :exec
DELETE FROM books
WHERE id = $1::UUID RETURNING *;
