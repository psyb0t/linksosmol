# linksosmol

A Servicepack application for short links and a key-protected management API.

- Use Docker-backed Make targets. Run `make check` for lint and race-enabled tests.
- Run `make generate-repos` after changing the link model and `make service-registration` after changing registered services.
- Keep secrets and SQLite files in ignored local paths. See README.md for configuration.
