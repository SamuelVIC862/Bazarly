-- name: CreateRefreshToken :exec
INSERT INTO refresh_tokens (id, user_id, jti, expires_at)
VALUES ($1, $2, $3, $4);

-- name: GetRefreshTokenByJTI :one
SELECT id, user_id, jti, expires_at, created_at FROM refresh_tokens
WHERE jti = $1;

-- name: DeleteRefreshTokenByJTI :exec
DELETE FROM refresh_tokens WHERE jti = $1;

-- name: DeleteRefreshTokensByUserID :exec
DELETE FROM refresh_tokens WHERE user_id = $1;
