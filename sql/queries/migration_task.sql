-- name: CreateMigrationTask :one
INSERT INTO migration_task (user_id, source_driver_id, target_driver_id, mode, delete_source, keep_path, force, status, total, created, updated)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, now(), now())
RETURNING *;

-- name: GetMigrationTask :one
SELECT *
FROM migration_task
WHERE id = $1;

-- name: ListMigrationTasks :many
SELECT *
FROM migration_task
WHERE user_id = $1
ORDER BY id DESC
LIMIT $2;

-- name: CountActiveTasksBySource :one
SELECT count(*)
FROM migration_task
WHERE source_driver_id = $1
  AND status IN ('pending', 'running');

-- name: UpdateMigrationTaskProgress :exec
UPDATE migration_task
SET done    = $2,
    skipped = $3,
    failed  = $4,
    total   = $5,
    updated = now()
WHERE id = $1;

-- name: FinishMigrationTask :exec
UPDATE migration_task
SET status   = $2,
    done     = $3,
    skipped  = $4,
    failed   = $5,
    total    = $6,
    message  = $7,
    failures = $8,
    updated  = now(),
    finished = now()
WHERE id = $1;

-- name: MarkInterruptedTasks :exec
UPDATE migration_task
SET status   = 'interrupted',
    message  = '服务重启，任务已中断',
    updated  = now(),
    finished = now()
WHERE status IN ('pending', 'running');

-- name: SetMigrationTaskStatus :exec
UPDATE migration_task
SET status  = $2,
    message = $3,
    updated = now()
WHERE id = $1;

-- name: UpdateMigrationTaskMessage :exec
UPDATE migration_task
SET message = $2,
    updated = now()
WHERE id = $1;
