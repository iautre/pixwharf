
-- name: GetFileById :one
SELECT *
FROM file
WHERE id = :id;

-- name: GetFileByKey :one
SELECT *
FROM file
WHERE key = :key
  AND deleted IS NULL;

-- name: ListFiles :many
SELECT *
FROM file
WHERE deleted IS NULL
ORDER BY created DESC;

-- name: ListFilesPage :many
SELECT *
FROM file
WHERE deleted IS NULL
  AND lower(COALESCE(name, '')) LIKE lower(:name_pattern)
  AND (CAST(:tags_filter AS TEXT) = '' OR instr(COALESCE(tags, '[]'), CAST(:tags_filter AS TEXT)) > 0)
ORDER BY created DESC, id DESC
LIMIT :page_size OFFSET :page_offset;

-- name: CountFilesPage :one
SELECT count(*)
FROM file
WHERE deleted IS NULL
  AND lower(COALESCE(name, '')) LIKE lower(:name_pattern)
  AND (CAST(:tags_filter AS TEXT) = '' OR instr(COALESCE(tags, '[]'), CAST(:tags_filter AS TEXT)) > 0);

-- name: InsertFile :one
INSERT INTO file (key, mime, name, ext, path, dir, width, height, md5, sha256,
                  size, user_id, app_id, driver_id, created, remark, meta)
VALUES (:key, :mime, :name, :ext, :path, :dir, :width, :height, :md5, :sha256,
        :size, :user_id, :app_id, :driver_id, :created, :remark, :meta)
RETURNING *;

-- name: UpdateFile :one
UPDATE file
SET key    = :key,
    mime   = :mime,
    name   = :name,
    ext    = :ext,
    path   = :path,
    dir    = :dir,
    width  = :width,
    height = :height,
    md5    = :md5,
    sha256 = :sha256,
    size   = :size,
    remark = :remark,
    meta   = :meta
WHERE id = :id
RETURNING *;

-- name: SoftDeleteFile :exec
UPDATE file
SET deleted = :deleted
WHERE key = :key;

-- name: UpdateFileMeta :exec
UPDATE file
SET remark = :remark,
    tags   = :tags
WHERE key = :key;

-- name: ListFilesByDriverId :many
SELECT *
FROM file
WHERE driver_id = :driver_id
  AND deleted IS NULL
ORDER BY id ASC;

-- name: UpdateFileStorage :exec
UPDATE file
SET driver_id = :driver_id,
    dir       = :dir,
    path      = :path
WHERE id = :id;

-- name: DeleteProcessesByFileId :exec
DELETE FROM file_process
WHERE file_id = :file_id;

-- name: GetProcessesByFileId :many
SELECT *
FROM file_process
WHERE file_id = :file_id;

-- name: InsertProcess :one
INSERT INTO file_process (file_id, type, size, name, dir, path, mime, status, created, updated)
VALUES (:file_id, :type, :size, :name, :dir, :path, :mime, :status, :created, :updated)
RETURNING *;

-- name: UpdateProcess :one
UPDATE file_process
SET size    = :size,
    status  = :status,
    updated = :updated
WHERE id = :id
RETURNING *;

-- name: InsertFileBiz :one
INSERT INTO file_biz (file_id, name, key)
VALUES (:file_id, :name, :key)
RETURNING *;

-- name: CountFilesByDriverId :one
SELECT count(*)
FROM file
WHERE driver_id = :driver_id
  AND deleted IS NULL;

-- name: ListFilesForMigration :many
SELECT id, key, ext, dir, path, md5, app_id, driver_id, created
FROM file
WHERE driver_id = :driver_id
  AND deleted IS NULL
ORDER BY id ASC;

-- name: StatsDriversByUserId :many
SELECT f.driver_id, count(*) AS file_count, CAST(COALESCE(sum(f.size), 0) AS INTEGER) AS total_size
FROM file f
         JOIN driver d ON d.id = f.driver_id
WHERE d.user_id = :user_id
  AND f.deleted IS NULL
GROUP BY f.driver_id;
