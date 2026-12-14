# pixwharf

A self-hosted image / file host. The frontend is compiled into the backend binary, so deployment is one executable plus a set of environment variables. Use PostgreSQL or SQLite as the database.

[简体中文](README.zh.md)

## Features

**Upload & library**
- Five ways to add files: file picker, paste a file, paste an image URL, copy an image from another web page, and drag-and-drop
- EXIF read in the browser before upload: capture time, camera, lens, GPS
- Pasted URLs are downloaded server-side (`POST /api/file-imports`) to avoid browser CORS limits
- Paginated library with filename search, tag filters, lightbox, and single-file delete
- Public links `/{key}/{tp}` redirect to object storage; append `?w=200|400|800` for a thumbnail — **without `w` it is always the original**

**Multiple storage drivers, direct upload**
- Aliyun OSS, Tencent COS, and local directory, any number at once
- Backend signs STS temporary credentials; files go straight to object storage, never through the server
- Per-driver access domain, CDN domain, and image style

**Migration between drivers**
- `copy`: copy each object to the target driver, optionally delete the source
- `switch`: only repoint files, no data copy — for buckets already synced with rclone / ossutil
- Background tasks with progress polling, cancellation, and persisted failure details

**For external systems**
- Apps with key/secret: call upload and STS endpoints with an `X-App-Secret` header
- `/mcp` exposes tools for apps, drivers, and files: list / search files, get info / URL, read content (images returned inline), upload, update metadata, delete, and AI tagging

**AI tagging (optional)**
- OpenAI-compatible vision endpoint generates Chinese tags and a one-line description; disabled when `AI_API_KEY` is unset

**Authentication**
- Account + verification-code login / registration, with Passkey and TOTP support
- Third-party OIDC login (Google, GitLab, Keycloak, etc.)
- The first registered account becomes admin

## Quick start

Prepare PostgreSQL + Redis, or just Redis if using SQLite. Tables are created on first start; no SQL import needed. The image is based on scratch and is about 46MB.

```bash
cp .env.example .env
# At minimum set REDIS_ADDR and SERVER_DOMAIN; pick one database:
#   PostgreSQL: set DATABASE_DSN, leave DATABASE_DRIVER empty
#   SQLite: clear DATABASE_DSN, set DATABASE_DRIVER=sqlite and SQLITE_PATH
make build                    # frontend is built inside the image; no local node needed
docker compose up -d
```

Open `http://localhost:8080`. The first registered account is the admin. Add a storage driver in the console before uploading.

You can also run the image directly (it always listens on `:80` internally):

```bash
docker run -d -p 8080:80 \
  -e HTTP_SERVER_ADDR=:80 \
  -e DATABASE_DSN='postgres://user:pass@host:5432/pixwharf?pool_max_conns=20' \
  -e REDIS_ADDR='redis:6379' \
  -e SERVER_DOMAIN='http://localhost:8080' \
  pixwharf
```

`docker run` does not read `.env`: pass variables with `-e` or `--env-file .env`. The latter does no `$` interpolation and keeps quotes, so do not quote the values.

For local development without an image, run `go run .`; the listen address comes from `HTTP_SERVER_ADDR` (default `:3030`).

## Common tasks

**Upload**: drop, paste, or pick files on the home page. Progress is shown per item; when done you get a link like `https://your-domain/{key}/1`.

**Thumbnails**: append `?w=200`, `?w=400`, or `?w=800`. OSS / COS use object-storage image processing; the local driver falls back to the original.

**AI tagging**: open a file in the console and click "AI recognize". Requires `AI_API_KEY`; `AI_API_BASE` and `AI_MODEL` are configurable.

**External systems**: create an app in the console to get a key/secret, then send the `X-App-Secret` header:
- `GET /sts/{appKey}` — exchange for STS credentials
- `POST /sts/{appKey}` — register an already-uploaded object
- `POST /upload/{appKey}` — server-side upload

**MCP**: point your client at `http://localhost:8080/mcp` (Streamable HTTP), authenticated with a browser session or Bearer token.

## Configuration

Everything is configured with environment variables; see [`.env.example`](.env.example) for the full list and defaults. Key points:

- `DATABASE_DSN` / `DATABASE_DRIVER` / `SQLITE_PATH`: pick one database. Switching drivers **does not migrate data**; the two stores are not interchangeable.
- `SERVER_DOMAIN`: domain used for generated image links; restart the container after changing it.
- `BASE_URL`: public URL, required over https; without it write operations are rejected with 403 by same-origin checks.
- `AUTH_ENCRYPTION_KEY`: required when `BASE_URL` is https, 32 bytes in base64 / hex (`openssl rand -base64 32`); cannot be rotated after enabling.
- Behind a reverse proxy, comment out `ports` in `compose.yaml` and use the external `docker_net` network at the end of the file.

Two compose gotchas: `$` in `.env` is interpolated, so quote passwords containing `$`; a misspelled variable silently injects an empty string, so check with `docker compose config`.

## API

Business endpoints are resource-oriented REST (plural resources, standard HTTP methods; legacy singular paths remain for compatibility):

| Method | Path | Description |
| --- | --- | --- |
| `GET` / `POST` | `/api/files` | list (`page`, `size`, `q`, `tag`) / create |
| `GET` / `PATCH` / `DELETE` | `/api/files/:key` | info / update / delete |
| `POST` | `/api/files/:key/ai-suggestions` | AI-generated tags and notes |
| `POST` | `/api/file-processes` | re-run derived-image processing |
| `POST` | `/api/file-imports` | import from a remote URL (`{"url":"...","name":"..."}`) |
| `GET` | `/api/sts-tokens` | STS credentials for the current user |
| `GET` / `POST` | `/api/apps`, `/api/drivers` | apps / storage drivers |
| `PATCH` / `DELETE` | `/api/apps/:id`, `/api/drivers/:id` | update / delete |
| `GET` / `POST` | `/api/migrations` | list / create migration tasks |
| `GET` / `PATCH` | `/api/migrations/:id` | progress / cancel (`{"status":"cancelled"}`) |

Authentication endpoints live under `/api/v1`, provided by [auth](https://github.com/iautre/auth):

| Method | Path | Description |
| --- | --- | --- |
| `POST` | `/api/v1/sessions` | login (`account`+`code` for TOTP, `target`+`code` for email code) |
| `DELETE` | `/api/v1/sessions/current` | logout |
| `POST` | `/api/v1/verification-codes` | send a verification code |
| `POST` | `/api/v1/registrations` | register |
| `GET` | `/api/v1/users/me` | current user |
| `GET` | `/api/v1/federated-providers` | available third-party logins |
| `GET` | `/federated/:provider/login` | start OIDC login |

Other account endpoints (Passkey, TOTP, provider management) are documented in auth.

## AI skill

[`skills/pixwharf/`](skills/pixwharf/) ships a skill that teaches an AI assistant what pixwharf is, what it can do, and how to drive it through MCP tools or the REST API. It is plain Markdown — installing it only copies files, nothing is executed.

One command:

```bash
curl -fsSL https://raw.githubusercontent.com/iautre/pixwharf/main/skills/pixwharf/install.sh | bash
```

This installs into `~/.workbuddy/skills/pixwharf`; restart the client so the skill list reloads, then check **Settings → Skills → Installed**. From a clone, run `bash skills/pixwharf/install.sh` instead. An existing install is backed up rather than overwritten; see [skills/pixwharf/README.md](skills/pixwharf/README.md) for destination and mirror options.

## Deployment

Production builds the image on CNB and the server pulls it; see [DEPLOY.md](DEPLOY.md) for configuration and steps.

## License

[MIT](LICENSE)
