-- name: CreateUser :one
INSERT INTO users (id, email, hashed_password) VALUES($1, $2, $3) RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: GetUserById :one
SELECT * FROM users WHERE id = $1;

-- name: CleareUsers :execresult
DELETE FROM users;

