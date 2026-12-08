
-- name: GetDriverById :one
SELECT *
FROM driver
WHERE id = :id;

-- name: GetDriversByUserId :many
SELECT *
FROM driver
WHERE user_id = :user_id
ORDER BY created DESC;

-- name: DeleteDriver :exec
DELETE FROM driver WHERE id = :id;

-- name: UpdateDriverStatus :one
UPDATE driver SET status = :status, updated = :updated WHERE id = :id RETURNING *;

-- name: GetDriverByKey :one
SELECT *
FROM driver
WHERE key = :key;

-- name: InsertDriver :one
INSERT INTO driver (user_id, provider, bucket, region, endpoint, sts_endpoint, key, secret,
                    dir, style, assume_role_id, status, domain, cdn, created, updated)
VALUES (:user_id, :provider, :bucket, :region, :endpoint, :sts_endpoint, :key, :secret,
        :dir, :style, :assume_role_id, :status, :domain, :cdn, :created, :updated)
RETURNING *;

-- name: UpdateDriver :one
UPDATE driver
SET provider       = :provider,
    bucket         = :bucket,
    region         = :region,
    endpoint       = :endpoint,
    sts_endpoint   = :sts_endpoint,
    key            = :key,
    secret         = :secret,
    dir            = :dir,
    style          = :style,
    assume_role_id = :assume_role_id,
    status         = :status,
    domain         = :domain,
    cdn            = :cdn,
    updated        = :updated
WHERE id = :id
RETURNING *;

-- name: GetAssumeRoleById :one
SELECT *
FROM driver_assume_role
WHERE id = :id;

-- name: InsertAssumeRole :one
INSERT INTO driver_assume_role (duration_seconds, role_arn, role_session_name, dir)
VALUES (:duration_seconds, :role_arn, :role_session_name, :dir)
RETURNING *;

-- name: UpdateAssumeRole :one
UPDATE driver_assume_role
SET duration_seconds  = :duration_seconds,
    role_arn          = :role_arn,
    role_session_name = :role_session_name,
    dir               = :dir
WHERE id = :id
RETURNING *;
