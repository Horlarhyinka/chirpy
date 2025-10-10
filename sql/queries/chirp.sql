
-- name: CreateChirp :one
INSERT INTO chirps (id, user_id, body) VALUES($1, $2, $3) RETURNING *;

-- name: GetAllChirps :many
SELECT * FROM chirps ORDER BY created_at ASC;

-- name: GetPaginatedAllChirps :many
SELECT * FROm chirps OFFSET (($1 - 1)*$2) LIMIT $2;

-- name: GetUserChirps :many
SELECT * FROM chirps WHERE user_id = $1 ORDER BY created_at ASC;

-- name: GetPaginatedUserChirps :many
SELECT * FROM chirps WHERE user_id = $1 OFFSET (($2 - 1) * $3) LIMIT $3;

-- name: GetChirpById :one
SELECT * FROM chirps WHERE id = $1;

-- name: DeleteChirp :execresult
DELETE FROM chirps WHERE id = $1;

