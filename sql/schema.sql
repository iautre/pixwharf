-- 真实 schema（pg_dump 导出，保留实际 nullable 情况）

CREATE TABLE IF NOT EXISTS public."user"
(
    id         integer NOT NULL PRIMARY KEY DEFAULT nextval('public.user_id_seq'::regclass),
    phone      character varying,
    email      character varying,
    nickname   character varying,
    "group"    character varying,
    status     integer,
    created    timestamp with time zone,
    updated    timestamp with time zone,
    token      character varying,
    last_login timestamp with time zone,
    aid        character varying
);

CREATE SEQUENCE IF NOT EXISTS public.user_id_seq AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;
ALTER SEQUENCE public.user_id_seq OWNED BY public."user".id;

CREATE TABLE IF NOT EXISTS public.app
(
    id          integer NOT NULL PRIMARY KEY DEFAULT nextval('public.app_id_seq'::regclass),
    user_id     integer,
    driver_id   integer,
    name        character varying,
    dir         character varying,
    key         character varying,
    secret      character varying,
    description character varying,
    status      integer,
    created     timestamp with time zone,
    updated     timestamp with time zone
);

CREATE SEQUENCE IF NOT EXISTS public.app_id_seq AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;
ALTER SEQUENCE public.app_id_seq OWNED BY public.app.id;

CREATE TABLE IF NOT EXISTS public.driver_assume_role
(
    id                integer NOT NULL PRIMARY KEY DEFAULT nextval('public.driver_assume_role_id_seq'::regclass),
    duration_seconds  integer,
    role_arn          character varying,
    role_session_name character varying,
    dir               character varying
);

CREATE SEQUENCE IF NOT EXISTS public.driver_assume_role_id_seq AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;
ALTER SEQUENCE public.driver_assume_role_id_seq OWNED BY public.driver_assume_role.id;

CREATE TABLE IF NOT EXISTS public.driver
(
    id             integer NOT NULL PRIMARY KEY DEFAULT nextval('public.driver_id_seq'::regclass),
    user_id        integer,
    provider       character varying,
    bucket         character varying,
    region         character varying,
    endpoint       character varying,
    sts_endpoint   character varying,
    key            character varying,
    secret         character varying,
    dir            character varying,
    style          character varying,
    assume_role_id integer,
    status         integer,
    created        timestamp with time zone,
    updated        timestamp with time zone,
    cdn            character varying,
    domain         character varying
);

CREATE SEQUENCE IF NOT EXISTS public.driver_id_seq AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;
ALTER SEQUENCE public.driver_id_seq OWNED BY public.driver.id;

CREATE TABLE IF NOT EXISTS public.file
(
    id        integer NOT NULL PRIMARY KEY DEFAULT nextval('public.file_id_seq'::regclass),
    key       character varying,
    mime      character varying,
    name      character varying,
    ext       character varying,
    path      character varying,
    dir       character varying,
    width     integer,
    height    integer,
    md5       character varying,
    sha256    character varying,
    size      integer,
    user_id   integer,
    app_id    integer,
    driver_id integer,
    created   timestamp with time zone,
    deleted   timestamp with time zone,
    remark    character varying,
    old_key   character varying,
    meta      jsonb,
    tags      jsonb DEFAULT '[]'::jsonb,
    CONSTRAINT file_unique UNIQUE (key)
);

CREATE SEQUENCE IF NOT EXISTS public.file_id_seq AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;
ALTER SEQUENCE public.file_id_seq OWNED BY public.file.id;

CREATE TABLE IF NOT EXISTS public.file_process
(
    id      integer NOT NULL PRIMARY KEY DEFAULT nextval('public.file_process_id_seq'::regclass),
    file_id integer,
    size    integer,
    path    character varying,
    style   character varying,
    name    character varying,
    status  character varying,
    type    character varying,
    mime    character varying,
    created timestamp with time zone,
    updated timestamp with time zone,
    dir     character varying
);

CREATE SEQUENCE IF NOT EXISTS public.file_process_id_seq AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;
ALTER SEQUENCE public.file_process_id_seq OWNED BY public.file_process.id;

CREATE TABLE IF NOT EXISTS public.file_biz
(
    id      integer NOT NULL PRIMARY KEY DEFAULT nextval('public.file_biz_id_seq'::regclass),
    file_id integer,
    name    character varying,
    key     character varying
);

CREATE SEQUENCE IF NOT EXISTS public.file_biz_id_seq AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;
ALTER SEQUENCE public.file_biz_id_seq OWNED BY public.file_biz.id;

CREATE TABLE IF NOT EXISTS public.migration_task
(
    id               integer NOT NULL PRIMARY KEY DEFAULT nextval('public.migration_task_id_seq'::regclass),
    user_id          integer,
    source_driver_id integer,
    target_driver_id integer,
    mode             character varying,
    delete_source    boolean DEFAULT false,
    keep_path        boolean DEFAULT true,
    force            boolean DEFAULT false,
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

CREATE SEQUENCE IF NOT EXISTS public.migration_task_id_seq AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;
ALTER SEQUENCE public.migration_task_id_seq OWNED BY public.migration_task.id;

CREATE INDEX IF NOT EXISTS migration_task_source_idx ON public.migration_task (source_driver_id, status);
