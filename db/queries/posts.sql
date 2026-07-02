-- name: CreatePost :exec
INSERT INTO posts (id, nome, descricao, criador, comunidade_id)
VALUES ($1, $2, $3, $4, $5);

-- name: GetPostByID :one
SELECT id, nome, descricao, criador, comunidade_id, created_at FROM posts
WHERE id = $1;

-- name: GetPostsByCommunity :many
SELECT id, nome, descricao, criador, comunidade_id, created_at FROM posts
WHERE comunidade_id = $1
ORDER BY created_at DESC;

-- name: GetPostsByUser :many
SELECT id, nome, descricao, criador, comunidade_id, created_at FROM posts
WHERE criador = $1
ORDER BY created_at DESC;

-- name: UpdatePost :exec
UPDATE posts
SET nome = $2, descricao = $3
WHERE id = $1;

-- name: DeletePost :exec
DELETE FROM posts WHERE id = $1;
