-- name: CreateUser :one
INSERT INTO users (
    id, username, email, password_hash, created_at, updated_at, role_name
)
VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1::UUID;

-- name: GetByEmail :one
SELECT * FROM users
WHERE email = $1::TEXT;

-- name: DeleteUser :one
DELETE FROM users
WHERE id = $1::UUID RETURNING *;
