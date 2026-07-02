-- name: CreateCommunity :exec
INSERT INTO communities (id, nome, senha, criador)
VALUES ($1, $2, $3, $4);

-- name: GetCommunityByID :one
SELECT id, nome, senha, criador, created_at FROM communities
WHERE id = $1;

-- name: GetCommunityByNomeAndSenha :one
SELECT id, nome, senha, criador, created_at FROM communities
WHERE nome = $1 AND senha = $2;

-- name: GetCommunitiesByUser :many
SELECT DISTINCT c.id, c.nome, c.senha, c.criador, c.created_at
FROM communities c
INNER JOIN community_participants cp ON c.id = cp.community_id
WHERE cp.user_id = $1
ORDER BY c.created_at DESC;

-- name: AddUserToCommunity :exec
INSERT INTO community_participants (community_id, user_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: GetCommunityParticipants :many
SELECT u.id, u.email, u.password, u.name, u.cpf
FROM users u
INNER JOIN community_participants cp ON u.id = cp.user_id
WHERE cp.community_id = $1
ORDER BY u.name;

-- name: IsUserInCommunity :one
SELECT EXISTS(
  SELECT 1 FROM community_participants
  WHERE community_id = $1 AND user_id = $2
) as is_member;

-- name: UpdateCommunity :exec
UPDATE communities
SET nome = $2, senha = $3
WHERE id = $1;

DELETE FROM communities WHERE id = $1;

-- name: DeleteCommunityParticipants :exec
DELETE FROM community_participants WHERE community_id = $1;
