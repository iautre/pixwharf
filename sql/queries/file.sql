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

-- name: ListFilesPage :many
-- 列表分页。name_pattern 传 '%关键词%'（无搜索时传 '%'），tags_filter 传 JSON 数组（无筛选时传 '[]'）。
SELECT *
FROM file
WHERE deleted IS NULL
  AND COALESCE(name, '') ILIKE sqlc.arg('name_pattern')::text
  AND COALESCE(tags, '[]'::jsonb) @> sqlc.arg('tags_filter')::jsonb
ORDER BY created DESC NULLS LAST, id DESC
LIMIT sqlc.arg('page_size') OFFSET sqlc.arg('page_offset');

-- name: CountFilesPage :one
SELECT count(*)
FROM file
WHERE deleted IS NULL
  AND COALESCE(name, '') ILIKE sqlc.arg('name_pattern')::text
  AND COALESCE(tags, '[]'::jsonb) @> sqlc.arg('tags_filter')::jsonb;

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

-- name: UpdateFileMeta :exec
UPDATE file
SET remark = sqlc.arg('remark'),
    tags   = sqlc.arg('tags')
WHERE key = sqlc.arg('key');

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

-- name: CountFilesByDriverId :one
SELECT count(*)
FROM file
WHERE driver_id = $1
  AND deleted IS NULL;

-- name: ListFilesForMigration :many
SELECT id, key, ext, dir, path, md5, app_id, driver_id, created
FROM file
WHERE driver_id = $1
  AND deleted IS NULL
ORDER BY id ASC;

-- name: StatsDriversByUserId :many
-- 存储驱动列表用：按驱动聚合文件数与占用字节。
-- 走 driver 表判断归属，而不是 file.user_id —— 早期数据的 user_id 可能为空。
SELECT f.driver_id, count(*) AS file_count, COALESCE(sum(f.size), 0)::bigint AS total_size
FROM file f
         JOIN driver d ON d.id = f.driver_id
WHERE d.user_id = $1
  AND f.deleted IS NULL
GROUP BY f.driver_id;
