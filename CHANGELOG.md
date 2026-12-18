# Changelog

## v0.1.1

- Include the Docker Compose file so `make up` starts the local SQLite stack from a checkout.

## v0.1.0

- Create, list, edit and delete short links through an API key protected REST API.
- Choose an HTTP redirect code or show a custom message and fallback link before a timed HTML redirect.
- Store links in local SQLite or PostgreSQL, with migrations applied at startup.
