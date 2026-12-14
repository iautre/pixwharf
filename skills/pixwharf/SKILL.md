---
name: pixwharf
description: Knowledge and usage guide for pixwharf, a self-hosted image and file hosting service with MCP tools. Use this skill when the user asks what pixwharf is, what it can do, how to upload or manage files in it, how to connect an AI client through MCP, how to call its REST API, or how to configure and deploy it.
---

# pixwharf

## Overview

pixwharf is a self-hosted image / file host. The Vue frontend is compiled into the Go backend binary, so a deployment is one executable plus environment variables. It stores file metadata in PostgreSQL or SQLite and pushes file bytes directly to object storage via signed STS credentials. An MCP server (`/mcp`) exposes file and library operations to AI clients.

Use this skill to answer "what is pixwharf / what can it do / how do I use it" and to drive pixwharf through MCP tools or its REST API. For deployment mechanics, see the repository's `DEPLOY.md`; full tool parameters live in `references/mcp-tools.md`, and REST/config details in `references/api-and-config.md`.

## Core concepts

- **key**: the unique identifier of a stored file; used in every file tool and API call.
- **public link**: `/{key}/{tp}` redirects to object storage. Append `?w=200|400|800` for a thumbnail; without `w` it is always the original.
- **app**: a namespace with key/secret for external systems. Each user has a default app; MCP uploads go into it.
- **driver**: a storage backend (Aliyun OSS, Tencent COS, or local directory). Multiple can be configured at once; the default app must be bound to one before uploads work.
- **auth**: account + verification code, TOTP, Passkey, and third-party OIDC. The first registered account becomes admin. API calls use a Bearer token.

## What it can do

- Five ways to add files: file picker, paste a file, paste an image URL, copy an image from another web page, and drag-and-drop. Pasted URLs are downloaded server-side through `POST /api/file-imports` to avoid browser CORS; EXIF (time, camera, lens, GPS) is read in the browser for local files.
- Browse a paginated library with filename search, tag filters, lightbox, and deletion.
- Store across multiple drivers with browser-direct uploads; migrate between drivers with `copy` (move objects) or `switch` (repoint only).
- Serve external systems through app key/secret endpoints and through MCP tools.
- Generate Chinese tags and a one-line description with an optional OpenAI-compatible vision model (`AI_API_KEY`).

## How to use it

### Through MCP (preferred for AI clients)

Point an MCP client at `http://<host>/mcp` using Streamable HTTP, authenticated with a Bearer token or a browser session. Tools are named `pixwharf_*` and fall into four groups:

| Group | Tools | Purpose |
| --- | --- | --- |
| Discovery | `pixwharf_list_apps`, `pixwharf_list_drivers`, `pixwharf_list_files` | Inspect apps, storage drivers, and all files |
| Lookup | `pixwharf_search_files`, `pixwharf_get_file_info`, `pixwharf_get_file_url`, `pixwharf_read_file` | Find files, read metadata, get links, read content |
| Mutation | `pixwharf_upload_file`, `pixwharf_update_file`, `pixwharf_delete_file` | Upload, edit remark/tags, delete |
| AI | `pixwharf_recognize_file` | Generate tags and a description (requires `AI_API_KEY`) |

Read `references/mcp-tools.md` for every tool's inputs, outputs, and limits before calling one. Key limits: upload and read are capped at 8 MB because MCP carries base64 in JSON; images are returned inline as image content, text as text content, and other types as base64.

### Through the REST API

Business endpoints are resource-oriented REST (plural resources, standard methods; legacy singular paths are still accepted). Auth endpoints live under `/api/v1`. See `references/api-and-config.md` for the full endpoint tables and authentication flow.

### Through the web console

Open the site, register the first account (it becomes admin), add a storage driver under the console's driver settings, then upload from the home page. Use the console to create apps, run migrations, and trigger AI recognition on a file's detail view.

### For external systems

Create an app in the console to get a key/secret, then send the `X-App-Secret` header to the compatibility endpoints:

- `GET /sts/{appKey}` — exchange for STS credentials
- `POST /sts/{appKey}` — register an already-uploaded object
- `POST /upload/{appKey}` — server-side upload

## Common workflows

**Upload a local image via MCP**: read the file's bytes, base64-encode them, call `pixwharf_upload_file` with `name`, `content`, and optionally `mime`; the tool returns `key` and `url`. The upload lands in the current user's default app / bound driver, so configure those first.

**Find and inspect a file**: call `pixwharf_search_files` with `q` or `tag` (page from 1, size up to 100), then `pixwharf_get_file_info` or `pixwharf_read_file` on a key. Use `pixwharf_get_file_url` to get an original link plus a 400px thumbnail link.

**Tag a library of images**: for each key, call `pixwharf_recognize_file`, review the suggested tags, then `pixwharf_update_file` to save remark and tags. Recognition is disabled without `AI_API_KEY`.

**Migrate storage**: create a job with `POST /api/migrations` (`copy` or `switch`), poll `GET /api/migrations/:id`, and cancel with `PATCH /api/migrations/:id` using `{"status":"cancelled"}`.

## Gotchas

- MCP upload/read 8 MB limit: use the console or external-system endpoints for larger files.
- Switching database drivers does not migrate data; PostgreSQL and SQLite stores are not interchangeable.
- `BASE_URL` is required over https; without it, same-origin checks reject writes with 403. `AUTH_ENCRYPTION_KEY` is also required over https.
- `SERVER_DOMAIN` controls generated links; restart after changing it.
- Auth endpoints use `/api/v1`, not `/api/auth`.

## Resources

- `references/mcp-tools.md` — full MCP tool parameters, outputs, and limits.
- `references/api-and-config.md` — REST and auth endpoints, environment variables, deployment notes.
