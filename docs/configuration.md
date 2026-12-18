---
title: Configuration
description: Configure the listener, key file, local SQLite storage, or a PostgreSQL deployment.
sidebar_position: 5
---

Provide settings as environment variables. The [example environment file](https://github.com/psyb0t/linksosmol/blob/main/.env.example) lists the binary settings.

| Variable | Default | Purpose |
| --- | --- | --- |
| `LINKSOSMOL_LISTEN_ADDRESS` | `127.0.0.1:8080` | Listener. Use `0.0.0.0:8080` inside a container. |
| `LINKSOSMOL_DB_DRIVER` | `sqlite` | `sqlite` or `postgres`. |
| `LINKSOSMOL_SQLITE_PATH` | `data/linksosmol.db` | SQLite file path. Its directory needs to be writable by the service. |
| `LINKSOSMOL_API_KEY_FILE` | | File containing the API key. Prefer a read-only secret mount. |
| `LINKSOSMOL_API_KEY` | | Key value when a mounted file is unavailable. |

Use exactly one key setting. Keys must be 24 to 256 bytes without spaces, commas, tabs, or line breaks. The key grants access to the entire management API. Use HTTPS at your proxy for off-host management traffic.

## SQLite

SQLite fits a single instance. Persist its containing directory so the service can manage the database and its write-ahead log together. The supplied Compose file binds to loopback. Change the host port with `LINKSOSMOL_HTTP_PORT` when needed.

## PostgreSQL

Create the database and an account that can migrate and modify its schema, then set `LINKSOSMOL_DB_DRIVER=postgres`.

| Variable | Default |
| --- | --- |
| `DB_POSTGRESQL_HOSTNAME` | Required |
| `DB_POSTGRESQL_PORT` | `5432` |
| `DB_POSTGRESQL_USERNAME` | Required |
| `DB_POSTGRESQL_PASSWORD` | Required |
| `DB_POSTGRESQL_DATABASE` | Required |
| `DB_POSTGRESQL_ISSSL` | `false`. Set `true` when the server requires TLS. |

Startup applies bundled migrations on both databases. A database or migration error prevents the service from starting.
