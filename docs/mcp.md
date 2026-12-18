---
title: MCP
description: Manage short links from an MCP client over Streamable HTTP.
sidebar_position: 6
---

Connect a Streamable HTTP MCP client to `http://127.0.0.1:8080/v1/mcp`. Use the host and port of your own instance. Send the administrator key in the `X-API-Key` header on every request.

The endpoint shares its links and API key with the [REST API](http-api.md). It returns JSON responses over Streamable HTTP without keeping a session or opening a separate event stream. Use a client that can set custom headers. Browser requests carrying an `Origin` header receive HTTP 403. Use HTTPS when connecting over a network.

If your reverse proxy connects to a loopback listener, set the upstream `Host` header to the loopback address. The MCP server rejects other host names on a loopback connection.

## Install the agent skill

The [psyb0t marketplace](https://github.com/psyb0t/agents) provides the `linksosmol` skill for Claude Code and Codex.

### Claude Code

Run these commands in Claude Code and enter the full MCP URL and API key when prompted.

```text
/plugin marketplace add psyb0t/agents
/plugin install linksosmol@psyb0t
```

### Codex

```bash
codex plugin marketplace add psyb0t/agents
codex plugin add linksosmol@psyb0t
```

Add the server to your Codex config and set `LINKSOSMOL_API_KEY` in the environment Codex reads. Use the actual endpoint if your instance runs elsewhere.

```toml
[mcp_servers.linksosmol]
url = "http://127.0.0.1:8080/v1/mcp"
env_http_headers = { "X-API-Key" = "LINKSOSMOL_API_KEY" }
```

### OpenClaw

Install the ClawHub plugin to load the skill, or install the standalone skill if you already manage skills with the ClawHub CLI.

```bash
openclaw plugins install clawhub:@psyb0t/linksosmol
# Or install only the skill:
clawhub install linksosmol
```

In the OpenClaw Gateway configuration, add your endpoint under `mcp.servers`. Provide `LINKSOSMOL_API_KEY` to the Gateway as a secret environment variable.

```json
{
  "mcp": {
    "servers": {
      "linksosmol": {
        "url": "http://127.0.0.1:8080/v1/mcp",
        "transport": "streamable-http",
        "headers": {"X-API-Key": "${LINKSOSMOL_API_KEY}"}
      }
    }
  }
}
```

Run `openclaw mcp doctor linksosmol --probe` to verify the connection.

## Tools

| Tool | Arguments | Result |
| --- | --- | --- |
| `create_link` | `targetUrl`, optional `code` and `redirect` | The created link. Omit the code to generate one and the redirect to use HTTP 302. |
| `get_link` | `code` | One link and its redirect settings. |
| `list_links` | Optional `limit` (1 to 100, default 50) and `offset` (default 0, maximum 1,000,000) | A page sorted by code. If `hasMore` is true, add `limit` to `offset` for the next page. |
| `update_link` | `code` and either `targetUrl`, `redirect`, or both | The updated link. A supplied redirect replaces the previous settings. |
| `delete_link` | `code` | The code and a deletion confirmation. The public short URL stops working. |

Tool results include structured JSON. A link result contains a public `path` such as `/demo`. Append it to the hostname you use for short links.

For example, call `create_link` with these arguments to show a message for five seconds before forwarding the visitor.

```json
{
  "code": "demo",
  "targetUrl": "https://example.com/",
  "redirect": {
    "mode": "html",
    "delaySeconds": 5,
    "message": "Opening the demo."
  }
}
```

See [Redirect behavior](redirects.md) for all status codes, the delay range, and the fallback link.

## Check the connection

From the [local setup](getting-started.md), send an initialization request using the key file.

```bash
curl -fsS http://127.0.0.1:8080/v1/mcp \
  -H @<(printf 'X-API-Key: %s\n' "$(cat secrets/api-key)") \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -d '{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "initialize",
    "params": {
      "protocolVersion": "2025-11-25",
      "capabilities": {},
      "clientInfo": {"name": "linksosmol-check", "version": "1.0.0"}
    }
  }'
```

The result includes `serverInfo.name` set to `linksosmol` and advertises the tools capability. HTTP 401 means the API key is missing or invalid.
