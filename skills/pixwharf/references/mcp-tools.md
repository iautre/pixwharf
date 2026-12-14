# pixwharf MCP tools

Endpoint: `http://<host>/mcp` (Streamable HTTP). Auth: browser session or Bearer token; the logged-in user is read from the request context and scopes all file operations.

All tools return a JSON object with a `data` field containing the serialized result. Image reads additionally return inline image content; text reads return inline text content. The server name is `pixwharf`.

## 1. `pixwharf_list_apps`

No inputs. Returns the current user's app list. Each app has an id, name, key, and bound driver id.

## 2. `pixwharf_list_drivers`

No inputs. Returns the current user's storage driver list (OSS, COS, or local), including names and ids.

## 3. `pixwharf_list_files`

No inputs. Returns all files for the current user (full list, not paginated). Prefer `pixwharf_search_files` for large libraries.

## 4. `pixwharf_get_file_info`

Input: `key` (string, required) — file key.
Returns the file record: key, name, size, mime, md5, remark, tags, created time.

## 5. `pixwharf_search_files`

Inputs:
- `page` (int) — 1-based page number
- `size` (int) — page size, max 100
- `q` (string) — filename substring filter
- `tag` (string) — exact tag filter

Returns `{ items: File[], total: number }`. Omit filters to list everything.

## 6. `pixwharf_get_file_url`

Input: `key` (string, required).
Returns `{ key, url, thumbUrl }`. `url` is `SERVER_DOMAIN/{key}/1`; `thumbUrl` appends `?w=400`. The tool verifies the file exists first.

## 7. `pixwharf_read_file`

Inputs:
- `key` (string, required)
- `maxBytes` (int) — max bytes to read, default and hard cap 8 MB

Behavior:
- images: returned as inline MCP image content (plus JSON metadata)
- text (`text/*`, `application/json`, `application/xml`, `application/javascript`, `application/x-yaml`): returned as inline text content
- anything else: returned as base64 in the JSON `data` field
- if the file exceeds the limit: `oversize: true`, truncated content, no inline content

Output fields: `key`, `mime`, `size`, `bytes`, and one of `text` / `base64`, plus optional `oversize`.

## 8. `pixwharf_upload_file`

Inputs:
- `name` (string, required) — filename
- `content` (string, required) — base64-encoded bytes
- `mime` (string, optional) — MIME type; detected from the bytes when omitted

Hard cap: 8 MB. Larger files must go through the console or external-system endpoints.

Behavior: resolves the current user's default app and its bound driver, injects them into the service context (the same path HTTP middleware uses), then runs the standard `FileService.Upload` — deduplication, EXIF extraction, and derived-image processing are identical to web uploads. Errors clearly if the default app has no driver bound.

Returns `{ key, url, name, size, md5 }`.

## 9. `pixwharf_update_file`

Inputs:
- `key` (string, required)
- `remark` (string) — new remark
- `tags` (string[]) — new tags, replaces existing

Returns the updated key, remark, and tags.

## 10. `pixwharf_delete_file`

Input: `key` (string, required).
Returns `{ key, deleted: true }`.

## 11. `pixwharf_recognize_file`

Input: `key` (string, required).
Uses the configured OpenAI-compatible vision endpoint on the file's public URL and returns `{ tags: string[], remark: string }`. Recognition is disabled unless `AI_API_KEY` is set; `AI_API_BASE` and `AI_MODEL` are configurable. The tool does not save the suggestion — call `pixwharf_update_file` to persist it.
