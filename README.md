# linksosmol

[![Go Reference](https://pkg.go.dev/badge/github.com/psyb0t/linksosmol.svg)](https://pkg.go.dev/github.com/psyb0t/linksosmol)
[![CI](https://github.com/psyb0t/linksosmol/actions/workflows/pipeline.yml/badge.svg?branch=main)](https://github.com/psyb0t/linksosmol/actions/workflows/pipeline.yml)
[![coverage](https://raw.githubusercontent.com/psyb0t/linksosmol/badges/coverage.svg)](https://github.com/psyb0t/linksosmol/actions/workflows/pipeline.yml)
[![version](https://raw.githubusercontent.com/psyb0t/linksosmol/badges/version.svg)](https://github.com/psyb0t/linksosmol/releases)
[![license](https://raw.githubusercontent.com/psyb0t/linksosmol/badges/license.svg)](LICENSE)
[![imported by](https://raw.githubusercontent.com/psyb0t/linksosmol/badges/importers.svg)](https://github.com/psyb0t/linksosmol/blob/badges/importers.md)
[![Docker Pulls](https://img.shields.io/docker/pulls/psyb0t/linksosmol?style=flat-square)](https://hub.docker.com/r/psyb0t/linksosmol)

Host short URLs on your own domain. Manage links through REST or Streamable HTTP MCP using an API key. A link can send visitors straight to its destination or show a message and a clickable fallback while they wait. Use SQLite for one instance or PostgreSQL for shared storage.

## Contents

- [Run locally](#run-locally)
- [Create a link](#create-a-link)
- [Connect an MCP client](#connect-an-mcp-client)
- [Documentation](#documentation)
- [Development](#development)
- [Support](#support)

## Run locally

From a source checkout, generate an API key and start the SQLite stack.

```bash
mkdir -p data secrets
chmod 700 data secrets
(umask 077; set -o noclobber; openssl rand -hex 32 > secrets/api-key)
make up
```

The service listens at `http://127.0.0.1:8080`. Set `LINKSOSMOL_HTTP_PORT` to change the host port. Use the [Docker quickstart](https://psyb0t.github.io/linksosmol/getting-started/) to run the published image without a checkout.

## Create a link

```bash
curl -fsS http://127.0.0.1:8080/v1/links \
  -H @<(printf 'X-API-Key: %s\n' "$(cat secrets/api-key)") \
  -H 'Content-Type: application/json' \
  -d '{
    "code": "demo",
    "targetUrl": "https://example.com/",
    "redirect": {"mode": "html", "delaySeconds": 5, "message": "Opening the demo."}
  }'
```

Open `http://127.0.0.1:8080/demo`. Visitors can wait five seconds or follow **click here** immediately. Omit the redirect object to use an immediate 302.

## Connect an MCP client

Use the Streamable HTTP endpoint at `http://127.0.0.1:8080/v1/mcp` and send the same `X-API-Key` header as the REST API. The server exposes tools to create, read, list, update, and delete links. See the [MCP guide](https://psyb0t.github.io/linksosmol/mcp/) for client settings and tool arguments.

## Documentation

Read the [linksosmol documentation](https://psyb0t.github.io/linksosmol/) for installation, the [management API](https://psyb0t.github.io/linksosmol/http-api/), [redirect modes](https://psyb0t.github.io/linksosmol/redirects/), and [database configuration](https://psyb0t.github.io/linksosmol/configuration/).

## Development

```bash
make check
make test-coverage
make docs-build
```

`make check` runs lint and tests against SQLite. `make test-coverage` also exercises the same HTTP contract against a PostgreSQL test container. `make docs-build` builds the Docusaurus site.

## Support

[GitHub Sponsors](https://github.com/sponsors/psyb0t) · [Buy Me a Coffee](https://www.buymeacoffee.com/psyb0t) · [Monero](https://github.com/psyb0t/sponsors#monero-xmr)
