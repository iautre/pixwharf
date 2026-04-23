-- name: GetAppByKey :one
SELECT *
FROM app
WHERE key = $1;

-- name: GetAppById :one
SELECT *
FROM app
WHERE id = $1;

-- name: DeleteApp :exec
DELETE FROM app WHERE id = $1;

-- name: UpdateAppInfo :one
UPDATE app
SET driver_id   = $1,
    dir         = $2,
    description = $3,
    updated     = $4
WHERE id = $5
RETURNING *;

-- name: GetAppsByUserId :many
SELECT *
FROM app
WHERE user_id = $1
ORDER BY created DESC;

-- name: GetUserDefaultApp :one
SELECT *
FROM app
WHERE user_id = $1
  AND name = $2
LIMIT 1;

-- name: InsertApp :one
INSERT INTO app (user_id, driver_id, name, dir, key, secret, description, status, created, updated)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: UpdateApp :one
UPDATE app
SET user_id     = $1,
    driver_id   = $2,
    name        = $3,
    dir         = $4,
    key         = $5,
    secret      = $6,
    description = $7,
    status      = $8,
    updated     = $9
WHERE id = $10
RETURNING *;
