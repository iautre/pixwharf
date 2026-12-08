
-- name: CreateMigrationTask :one
INSERT INTO migration_task (user_id, source_driver_id, target_driver_id, mode, delete_source, keep_path, force, status, total, created, updated)
VALUES (:user_id, :source_driver_id, :target_driver_id, :mode, :delete_source, :keep_path, :force, :status, :total, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING *;

-- name: GetMigrationTask :one
SELECT *
FROM migration_task
WHERE id = :id;

-- name: ListMigrationTasks :many
SELECT *
FROM migration_task
WHERE user_id = :user_id
ORDER BY id DESC
LIMIT :limit;

-- name: CountActiveTasksBySource :one
SELECT count(*)
FROM migration_task
WHERE source_driver_id = :source_driver_id
  AND status IN ('pending', 'running');

-- name: UpdateMigrationTaskProgress :exec
UPDATE migration_task
SET done    = :done,
    skipped = :skipped,
    failed  = :failed,
    total   = :total,
    updated = CURRENT_TIMESTAMP
WHERE id = :id;

-- name: FinishMigrationTask :exec
UPDATE migration_task
SET status   = :status,
    done     = :done,
    skipped  = :skipped,
    failed   = :failed,
    total    = :total,
    message  = :message,
    failures = :failures,
    updated  = CURRENT_TIMESTAMP,
    finished = CURRENT_TIMESTAMP
WHERE id = :id;

-- name: MarkInterruptedTasks :exec
UPDATE migration_task
SET status   = 'interrupted',
    message  = 'interrupted by restart',
    updated  = CURRENT_TIMESTAMP,
    finished = CURRENT_TIMESTAMP
WHERE status IN ('pending', 'running');

-- name: SetMigrationTaskStatus :exec
UPDATE migration_task
SET status  = :status,
    message = :message,
    updated = CURRENT_TIMESTAMP
WHERE id = :id;

-- name: UpdateMigrationTaskMessage :exec
UPDATE migration_task
SET message = :message,
    updated = CURRENT_TIMESTAMP
WHERE id = :id;
