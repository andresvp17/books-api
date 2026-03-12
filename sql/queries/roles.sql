-- name: GetRoleByName :one
SELECT * FROM roles
WHERE role_name = $1::TEXT;
