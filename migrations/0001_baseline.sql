-- 0001 baseline：imgagent 全部表结构基线。
-- 全部 IF NOT EXISTS，对存量生产库（已建表）幂等无害；全新库则一次性建好。

CREATE SEQUENCE IF NOT EXISTS public.user_id_seq AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;

CREATE SEQUENCE IF NOT EXISTS public.app_id_seq AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;

CREATE SEQUENCE IF NOT EXISTS public.driver_assume_role_id_seq AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;

CREATE SEQUENCE IF NOT EXISTS public.driver_id_seq AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;

CREATE SEQUENCE IF NOT EXISTS public.file_id_seq AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;

CREATE SEQUENCE IF NOT EXISTS public.file_process_id_seq AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;

CREATE SEQUENCE IF NOT EXISTS public.file_biz_id_seq AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;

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

ALTER SEQUENCE public.app_id_seq OWNED BY public.app.id;

CREATE TABLE IF NOT EXISTS public.driver_assume_role
(
    id                integer NOT NULL PRIMARY KEY DEFAULT nextval('public.driver_assume_role_id_seq'::regclass),
    duration_seconds  integer,
    role_arn          character varying,
    role_session_name character varying,
    dir               character varying
);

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
    CONSTRAINT file_unique UNIQUE (key)
);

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

ALTER SEQUENCE public.file_process_id_seq OWNED BY public.file_process.id;

CREATE TABLE IF NOT EXISTS public.file_biz
(
    id      integer NOT NULL PRIMARY KEY DEFAULT nextval('public.file_biz_id_seq'::regclass),
    file_id integer,
    name    character varying,
    key     character varying
);

ALTER SEQUENCE public.file_biz_id_seq OWNED BY public.file_biz.id;
