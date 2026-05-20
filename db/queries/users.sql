-- name: CreateUser :exec
INSERT INTO users (id, email, password, name, cpf)
VALUES ($1, $2, $3, $4, $5);

-- name: GetUserByEmail :one
SELECT id, email, password, name, cpf FROM users
WHERE email = $1;

-- name: GetUserByCpf :one
SELECT id, email, password, name, cpf FROM users
WHERE cpf = $1;

-- name: GetAllUsers :many
SELECT id, email, password, name, cpf FROM users;

-- name: GetUserByID :one
SELECT id, email, password, name, cpf FROM users
WHERE id = $1;

-- name: UpdateUser :exec
UPDATE users
SET email = $2, password = $3, name = $4 = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: DeleteUserByID :exec
DELETE FROM users WHERE id = $1;
