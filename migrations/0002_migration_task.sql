-- 0002：驱动迁移任务表。
-- 迁移不再跑在 HTTP 请求里：一次请求可能持续几分钟，网关/nginx 会先超时。
-- 每次迁移落一条任务记录，前端轮询进度，进程重启后残留任务标记为 interrupted。

CREATE SEQUENCE IF NOT EXISTS public.migration_task_id_seq AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;

CREATE TABLE IF NOT EXISTS public.migration_task
(
    id               integer NOT NULL PRIMARY KEY DEFAULT nextval('public.migration_task_id_seq'::regclass),
    user_id          integer,
    source_driver_id integer,
    target_driver_id integer,
    -- copy：搬运对象并改写 file 指向；switch：只改写 file 指向，不动对象
    mode             character varying,
    -- copy 模式：迁移完成后删除源对象
    delete_source    boolean DEFAULT false,
    -- switch 模式：保持原 path 不变（适合用 rclone/ossutil 原样同步整个桶）
    keep_path        boolean DEFAULT true,
    -- switch 模式：抽样校验目标缺失时是否强制继续
    force            boolean DEFAULT false,
    -- pending / running / success / failed / canceled / interrupted
    status           character varying,
    total            integer DEFAULT 0,
    done             integer DEFAULT 0,
    skipped          integer DEFAULT 0,
    failed           integer DEFAULT 0,
    message          text,
    failures         jsonb,
    created          timestamp with time zone,
    updated          timestamp with time zone,
    finished         timestamp with time zone
);

ALTER SEQUENCE public.migration_task_id_seq OWNED BY public.migration_task.id;

CREATE INDEX IF NOT EXISTS migration_task_source_idx ON public.migration_task (source_driver_id, status);
