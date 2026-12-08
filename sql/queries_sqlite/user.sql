
-- name: GetUserById :one
SELECT *
FROM "user"
WHERE id = :id;

-- name: GetUserByPhone :one
SELECT *
FROM "user"
WHERE phone = :phone;

-- name: GetUserByToken :one
SELECT *
FROM "user"
WHERE token = :token;

-- name: InsertUser :one
INSERT INTO "user" (phone, email, nickname, "group", status, created, updated, token)
VALUES (:phone, :email, :nickname, :group, :status, :created, :updated, :token)
RETURNING *;

-- name: UpdateUser :one
UPDATE "user"
SET phone      = :phone,
    email      = :email,
    nickname   = :nickname,
    "group"    = :group,
    status     = :status,
    updated    = :updated,
    token      = :token,
    last_login = :last_login
WHERE id = :id
RETURNING *;

-- name: UpdateUserToken :exec
UPDATE "user"
SET token      = :token,
    last_login = :last_login
WHERE id = :id;
