---
title: HTTP API
description: Look up authentication, request fields, pagination, status codes, and examples for the links API.
sidebar_position: 3
---

## Management endpoints

Send the administrator key in `X-API-Key`. Send request bodies with `Content-Type: application/json`.

For the same operations through an MCP client, see [MCP](mcp.md).

| Method and path | Success | Behavior |
| --- | --- | --- |
| `POST /v1/links` | 201 | Creates a link and returns its management path in `Location`. |
| `GET /v1/links` | 200 | Lists links in ascending code order. |
| `GET /v1/links/{code}` | 200 | Reads one link. |
| `PATCH /v1/links/{code}` | 200 | Edits a destination or replaces redirect settings. |
| `DELETE /v1/links/{code}` | 204 | Deletes a link. |

### Create or edit

On create, `targetUrl` is required. Leave out `code` to generate one. Custom codes contain 1 to 64 lowercase letters, digits, hyphens, or underscores. Start with a letter or digit. The codes `v1` and `healthz` are reserved.

On patch, provide `targetUrl`, `redirect`, or both. The `redirect` object replaces the previous settings in full. Targets must use HTTP or HTTPS, include a hostname, and contain no embedded credentials. The maximum length is 4096 bytes.

```bash
curl -fsS -X PATCH http://127.0.0.1:8080/v1/links/demo \
  -H @<(printf 'X-API-Key: %s\n' "$(cat secrets/api-key)") \
  -H 'Content-Type: application/json' \
  -d '{"targetUrl":"https://example.org/","redirect":{"mode":"http","statusCode":308}}'
```

Link responses include `code`, `path`, `targetUrl`, `redirect`, `createdAt`, and `updatedAt`. Times use UTC. Append the public `path` to your short-link origin. See [Redirect behavior](redirects.md) for mode-specific fields.

### List pages

Use `limit` (1 to 100, default 50) and `offset` (0 to 1,000,000, default 0). The response contains `items`, the applied `limit` and `offset`, and `hasMore`. When `hasMore` is true, add `limit` to `offset`. A page beyond the end has an empty `items` array.

### Errors

| Status | Meaning |
| --- | --- |
| 400 | Invalid fields, query parameters, or JSON. |
| 401 | Missing or invalid API key. |
| 404 | Unknown link. |
| 409 | The requested code is taken. |
| 413 | Request exceeds 32 KiB. |
| 415 | The body is not marked as JSON. |

Errors return a JSON envelope with a stable `code` and a human-readable `message`.

## Public endpoints

`GET /{code}` serves a redirect or wait page. `HEAD /{code}` returns the status and headers without a body. `GET /healthz` returns 204 once the server starts.
