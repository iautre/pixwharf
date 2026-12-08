
-- name: GetAppByKey :one
SELECT *
FROM app
WHERE key = :key;

-- name: GetAppById :one
SELECT *
FROM app
WHERE id = :id;

-- name: DeleteApp :exec
DELETE FROM app WHERE id = :id;

-- name: UpdateAppInfo :one
UPDATE app
SET driver_id   = :driver_id,
    dir         = :dir,
    description = :description,
    updated     = :updated
WHERE id = :id
RETURNING *;

-- name: GetAppsByUserId :many
SELECT *
FROM app
WHERE user_id = :user_id
ORDER BY created DESC;

-- name: GetUserDefaultApp :one
SELECT *
FROM app
WHERE user_id = :user_id
  AND name = :name
LIMIT 1;

-- name: InsertApp :one
INSERT INTO app (user_id, driver_id, name, dir, key, secret, description, status, created, updated)
VALUES (:user_id, :driver_id, :name, :dir, :key, :secret, :description, :status, :created, :updated)
RETURNING *;

-- name: UpdateApp :one
UPDATE app
SET user_id     = :user_id,
    driver_id   = :driver_id,
    name        = :name,
    dir         = :dir,
    key         = :key,
    secret      = :secret,
    description = :description,
    status      = :status,
    updated     = :updated
WHERE id = :id
RETURNING *;
