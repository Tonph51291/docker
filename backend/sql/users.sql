-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: ListUsers :many
SELECT * FROM users ORDER BY id;

-- name: UpdateUser :one
-- Cập nhật từng phần: field nào truyền NULL thì GIỮ NGUYÊN giá trị cũ (COALESCE).
UPDATE users
SET email = COALESCE(sqlc.narg('email'), email),
    name  = COALESCE(sqlc.narg('name'), name)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: CreateUser :one
INSERT INTO users (email, name)
VALUES ($1, $2)
RETURNING *;
