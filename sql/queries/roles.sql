-- name: GetRoleByName :one
SELECT * FROM roles
WHERE id = $1::TEXT;
