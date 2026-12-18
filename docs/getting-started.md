---
title: Getting started
description: Run the Docker image with local SQLite and create your first short link with curl.
sidebar_position: 2
---

Docker is enough to start the service. Run these commands in a directory where you want to keep its database and key.

```bash
mkdir -p data secrets
chmod 700 data secrets
(umask 077; set -o noclobber; openssl rand -hex 32 > secrets/api-key)

docker run -d --name linksosmol \
  --user "$(id -u):$(id -g)" \
  --read-only --cap-drop ALL --security-opt no-new-privileges \
  -p 127.0.0.1:8080:8080 \
  -v "$PWD/data:/data" \
  -v "$PWD/secrets/api-key:/run/secrets/api_key:ro" \
  -e LINKSOSMOL_LISTEN_ADDRESS=0.0.0.0:8080 \
  -e LINKSOSMOL_SQLITE_PATH=/data/linksosmol.db \
  -e LINKSOSMOL_API_KEY_FILE=/run/secrets/api_key \
  psyb0t/linksosmol:latest run
```

If you cloned the repository, `make up` starts the [SQLite Compose service](https://github.com/psyb0t/linksosmol/blob/main/docker-compose.yml). Keep the key and data directory when you recreate the container.

```bash
curl -fsS http://127.0.0.1:8080/healthz

curl -fsS http://127.0.0.1:8080/v1/links \
  -H @<(printf 'X-API-Key: %s\n' "$(cat secrets/api-key)") \
  -H 'Content-Type: application/json' \
  -d '{
    "code": "demo",
    "targetUrl": "https://example.com/",
    "redirect": {"mode": "html", "delaySeconds": 5, "message": "Opening the demo."}
  }'
```

Open `http://127.0.0.1:8080/demo`. Wait five seconds or follow **click here** immediately. See the [API reference](http-api.md) to edit the destination or delete the link.
