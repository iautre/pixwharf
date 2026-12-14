# pixwharf API and configuration reference

## Business REST API

Resource-oriented: plural resources, standard HTTP methods. Legacy singular paths are kept for compatibility but new integrations should use these.

| Method | Path | Description |
| --- | --- | --- |
| `GET` / `POST` | `/api/files` | list (`page`, `size`, `q`, `tag`) / create (multipart or JSON) |
| `GET` / `PATCH` / `DELETE` | `/api/files/:key` | info / update remark & tags / delete |
| `POST` | `/api/files/:key/ai-suggestions` | AI-generated tags and notes |
| `POST` | `/api/file-processes` | re-run derived-image processing |
| `POST` | `/api/file-imports` | import a file from a remote http(s) URL: `{"url":"...","name":"..."}`; server downloads (50 MB cap, 30 s timeout) and runs the same upload pipeline |
| `GET` | `/api/sts-tokens` | STS credentials for the current user |
| `GET` / `POST` | `/api/apps`, `/api/drivers` | apps / storage drivers |
| `PATCH` / `DELETE` | `/api/apps/:id`, `/api/drivers/:id` | update / delete |
| `GET` / `POST` | `/api/migrations` | list / create migration tasks |
| `GET` / `PATCH` | `/api/migrations/:id` | progress / cancel (`{"status":"cancelled"}`) |

Migration task modes:
- `copy` — copy each object to the target driver, optionally delete the source
- `switch` — only repoint file records, no data copy; for buckets already synced externally

## Authentication API (provided by auth, under `/api/v1`)

| Method | Path | Description |
| --- | --- | --- |
| `POST` | `/api/v1/sessions` | login: `account`+`code` for TOTP, `target`+`code` for email code |
| `DELETE` | `/api/v1/sessions/current` | logout |
| `POST` | `/api/v1/verification-codes` | send a verification code |
| `POST` | `/api/v1/registrations` | register |
| `GET` | `/api/v1/users/me` | current user |
| `GET` | `/api/v1/federated-providers` | available third-party logins |
| `GET` | `/federated/:provider/login` | start OIDC login |

Other account endpoints (Passkey, TOTP, provider management) are documented in the auth project. Collection responses use `{ items, total }`.

Note: auth paths are `/api/v1/*`, not `/api/auth/*`. Protocol endpoints (`/oauth2`, `/oidc`, `/.well-known`, `/federated`) are not REST resources and are intentionally unchanged.

## External-system endpoints (app key/secret)

Create an app in the console, then send the `X-App-Secret` header:

- `GET /sts/{appKey}` — exchange for STS credentials
- `POST /sts/{appKey}` — register an object that was already uploaded to storage
- `POST /upload/{appKey}` — server-side upload

## Environment variables

Full list and defaults are in the repository's `.env.example`. Key points:

- `DATABASE_DSN` / `DATABASE_DRIVER` / `SQLITE_PATH` — choose one database. For PostgreSQL set `DATABASE_DSN` and leave `DATABASE_DRIVER` empty; for SQLite clear `DATABASE_DSN`, set `DATABASE_DRIVER=sqlite` and `SQLITE_PATH`. Switching drivers does not migrate data.
- `REDIS_ADDR` — Redis address; required for both backends.
- `SERVER_DOMAIN` — domain used to generate image links; restart after changing.
- `BASE_URL` — public URL, required over https; without it same-origin checks reject writes with 403.
- `AUTH_ENCRYPTION_KEY` — required when `BASE_URL` is https: 32 bytes in base64 or hex (`openssl rand -base64 32`); cannot be rotated after enabling.
- `HTTP_SERVER_ADDR` — listen address, default `:3030` for `go run`; the container always listens on `:80`.
- `AI_API_KEY` / `AI_API_BASE` / `AI_MODEL` — optional AI tagging via an OpenAI-compatible vision endpoint.
- `SQLITE_READ_CONNS` — SQLite read-connection count (default 8).

Compose gotchas: `$` in `.env` is interpolated, so quote passwords containing `$`; a misspelled variable injects an empty string, so verify with `docker compose config`. `docker run` does not read `.env` — pass variables with `-e` or `--env-file .env`.

## Quick start

```bash
cp .env.example .env
# set REDIS_ADDR and SERVER_DOMAIN; choose PostgreSQL or SQLite
make build
docker compose up -d
```

Open `http://localhost:8080`, register the first account (admin), add a storage driver in the console, then upload. The image is scratch-based and about 46 MB. For local development without an image, run `go run .`.

## Deployment

Production builds the image on CNB and the server pulls it. From the repo, `make deploy` triggers the CNB build via `make cnb-build` (requires a CNB token with `repo-cnb-trigger:rw`) and then pulls the image on the server and restarts the container. See `DEPLOY.md` for details.
