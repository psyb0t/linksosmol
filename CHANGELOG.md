# Changelog

## v0.2.0

- Manage links from MCP clients over Streamable HTTP at `/v1/mcp` using the existing API key.
- Package the linksosmol skill for ClawHub, Claude Code, and Codex. Publish the ClawHub plugin and MCP Registry entry on release tags.
- Add GitHub funding links and Dependabot cooldowns for Go modules and GitHub Actions.
- Drain active HTTP requests before closing the database during shutdown.

## v0.1.1

- Include the Docker Compose file so `make up` starts the local SQLite stack from a checkout.

## v0.1.0

- Create, list, edit and delete short links through an API key protected REST API.
- Choose an HTTP redirect code or show a custom message and fallback link before a timed HTML redirect.
- Store links in local SQLite or PostgreSQL, with migrations applied at startup.
