-- name: GetDriverById :one
SELECT *
FROM driver
WHERE id = $1;

-- name: GetDriversByUserId :many
SELECT *
FROM driver
WHERE user_id = $1
ORDER BY created DESC;

-- name: DeleteDriver :exec
DELETE FROM driver WHERE id = $1;

-- name: UpdateDriverStatus :one
UPDATE driver SET status = $1, updated = $2 WHERE id = $3 RETURNING *;

-- name: GetDriverByKey :one
SELECT *
FROM driver
WHERE key = $1;

-- name: InsertDriver :one
INSERT INTO driver (user_id, provider, bucket, region, endpoint, sts_endpoint, key, secret,
                    dir, style, assume_role_id, status, domain, cdn, created, updated)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
RETURNING *;

-- name: UpdateDriver :one
UPDATE driver
SET provider       = $1,
    bucket         = $2,
    region         = $3,
    endpoint       = $4,
    sts_endpoint   = $5,
    key            = $6,
    secret         = $7,
    dir            = $8,
    style          = $9,
    assume_role_id = $10,
    status         = $11,
    domain         = $12,
    cdn            = $13,
    updated        = $14
WHERE id = $15
RETURNING *;

-- name: GetAssumeRoleById :one
SELECT *
FROM driver_assume_role
WHERE id = $1;

-- name: InsertAssumeRole :one
INSERT INTO driver_assume_role (duration_seconds, role_arn, role_session_name, dir)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UpdateAssumeRole :one
UPDATE driver_assume_role
SET duration_seconds  = $1,
    role_arn          = $2,
    role_session_name = $3,
    dir               = $4
WHERE id = $5
RETURNING *;
