-- SQLite schema for SQLC（与 schema.sql 一一对应，仅供 SQLite 后端初始化）
-- 类型声明刻意选成能和 PostgreSQL 生成代码对齐的写法：
--   TEXT -> string / pgtype.Text    DATETIME -> time.Time / pgtype.Timestamptz
--   INTEGER -> int64（nullable 时 override 成 pgtype.Int4）
--   BOOLEAN -> bool / sql.NullBool（适配层转 pgtype.Bool）
-- 列顺序必须与 schema.sql 完全一致：所有查询用 SELECT *，顺序错了模型就错位。
-- SQLite 不支持 schema 前缀、SEQUENCE、OWNED BY 和 jsonb，JSON 列用 TEXT 存。

CREATE TABLE IF NOT EXISTS "user"
(
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    phone      TEXT,
    email      TEXT,
    nickname   TEXT,
    "group"    TEXT,
    status     INTEGER,
    created    DATETIME,
    updated    DATETIME,
    token      TEXT,
    last_login DATETIME,
    aid        TEXT
);

CREATE TABLE IF NOT EXISTS app
(
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id     INTEGER,
    driver_id   INTEGER,
    name        TEXT,
    dir         TEXT,
    key         TEXT,
    secret      TEXT,
    description TEXT,
    status      INTEGER,
    created     DATETIME,
    updated     DATETIME
);

CREATE TABLE IF NOT EXISTS driver_assume_role
(
    id                INTEGER PRIMARY KEY AUTOINCREMENT,
    duration_seconds  INTEGER,
    role_arn          TEXT,
    role_session_name TEXT,
    dir               TEXT
);

CREATE TABLE IF NOT EXISTS driver
(
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id        INTEGER,
    provider       TEXT,
    bucket         TEXT,
    region         TEXT,
    endpoint       TEXT,
    sts_endpoint   TEXT,
    key            TEXT,
    secret         TEXT,
    dir            TEXT,
    style          TEXT,
    assume_role_id INTEGER,
    status         INTEGER,
    created        DATETIME,
    updated        DATETIME,
    cdn            TEXT,
    domain         TEXT
);

CREATE TABLE IF NOT EXISTS file
(
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    key       TEXT,
    mime      TEXT,
    name      TEXT,
    ext       TEXT,
    path      TEXT,
    dir       TEXT,
    width     INTEGER,
    height    INTEGER,
    md5       TEXT,
    sha256    TEXT,
    size      INTEGER,
    user_id   INTEGER,
    app_id    INTEGER,
    driver_id INTEGER,
    created   DATETIME,
    deleted   DATETIME,
    remark    TEXT,
    old_key   TEXT,
    meta      TEXT,
    tags      TEXT DEFAULT '[]',
    CONSTRAINT file_unique UNIQUE (key)
);

CREATE TABLE IF NOT EXISTS file_process
(
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id INTEGER,
    size    INTEGER,
    path    TEXT,
    style   TEXT,
    name    TEXT,
    status  TEXT,
    type    TEXT,
    mime    TEXT,
    created DATETIME,
    updated DATETIME,
    dir     TEXT
);

CREATE TABLE IF NOT EXISTS file_biz
(
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id INTEGER,
    name    TEXT,
    key     TEXT
);

CREATE TABLE IF NOT EXISTS migration_task
(
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id          INTEGER,
    source_driver_id INTEGER,
    target_driver_id INTEGER,
    mode             TEXT,
    delete_source    BOOLEAN DEFAULT 0,
    keep_path        BOOLEAN DEFAULT 1,
    force            BOOLEAN DEFAULT 0,
    status           TEXT,
    total            INTEGER DEFAULT 0,
    done             INTEGER DEFAULT 0,
    skipped          INTEGER DEFAULT 0,
    failed           INTEGER DEFAULT 0,
    message          TEXT,
    failures         TEXT,
    created          DATETIME,
    updated          DATETIME,
    finished         DATETIME
);

CREATE INDEX IF NOT EXISTS migration_task_source_idx ON migration_task (source_driver_id, status);
