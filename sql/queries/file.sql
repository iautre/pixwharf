-- name: GetFileById :one
SELECT *
FROM file
WHERE id = $1;

-- name: GetFileByKey :one
SELECT *
FROM file
WHERE key = $1
  AND deleted IS NULL;

-- name: ListFiles :many
SELECT *
FROM file
WHERE deleted IS NULL
ORDER BY created DESC;

-- name: InsertFile :one
INSERT INTO file (key, mime, name, ext, path, dir, width, height, md5, sha256,
                  size, user_id, app_id, driver_id, created, remark, meta)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
RETURNING *;

-- name: UpdateFile :one
UPDATE file
SET key    = $1,
    mime   = $2,
    name   = $3,
    ext    = $4,
    path   = $5,
    dir    = $6,
    width  = $7,
    height = $8,
    md5    = $9,
    sha256 = $10,
    size   = $11,
    remark = $12,
    meta   = $13
WHERE id = $14
RETURNING *;

-- name: SoftDeleteFile :exec
UPDATE file
SET deleted = $1
WHERE key = $2;

-- name: ListFilesByDriverId :many
SELECT *
FROM file
WHERE driver_id = $1
  AND deleted IS NULL
ORDER BY id ASC;

-- name: UpdateFileStorage :exec
UPDATE file
SET driver_id = $1,
    dir       = $2,
    path      = $3
WHERE id = $4;

-- name: DeleteProcessesByFileId :exec
DELETE FROM file_process
WHERE file_id = $1;

-- name: GetProcessesByFileId :many
SELECT *
FROM file_process
WHERE file_id = $1;

-- name: InsertProcess :one
INSERT INTO file_process (file_id, type, size, name, dir, path, mime, status, created, updated)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: UpdateProcess :one
UPDATE file_process
SET size    = $1,
    status  = $2,
    updated = $3
WHERE id = $4
RETURNING *;

-- name: InsertFileBiz :one
INSERT INTO file_biz (file_id, name, key)
VALUES ($1, $2, $3)
RETURNING *;
