-- name: GetUserById :one
SELECT *
FROM "user"
WHERE id = $1;

-- name: GetUserByPhone :one
SELECT *
FROM "user"
WHERE phone = $1;

-- name: GetUserByToken :one
SELECT *
FROM "user"
WHERE token = $1;

-- name: InsertUser :one
INSERT INTO "user" (phone, email, nickname, "group", status, created, updated, token)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: UpdateUser :one
UPDATE "user"
SET phone      = $1,
    email      = $2,
    nickname   = $3,
    "group"    = $4,
    status     = $5,
    updated    = $6,
    token      = $7,
    last_login = $8
WHERE id = $9
RETURNING *;

-- name: UpdateUserToken :exec
UPDATE "user"
SET token      = $1,
    last_login = $2
WHERE id = $3;
