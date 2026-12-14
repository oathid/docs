---
title: Deploy with Docker Compose
description: "Run OathID on one Linux host with Docker Compose, the release images, your secrets and TLS."
linkTitle: Deploy with Compose
weight: 10
---

This guide runs OathID on one Linux host with Docker Compose and the release images.
The stack has the server, PostgreSQL, the account UI and the admin UI.

The Compose file of the [quickstart](/get-started/quickstart.md) is for development
only. This guide uses the release images, your own secrets and a TLS terminator.

## Prerequisites

- A Linux host with Docker Engine 24 or a newer version, and Docker Compose 2.24 or a
  newer version
- A DNS name for the sign-in host, for example `login.example.com`
- A TLS terminator on the host, for example a reverse proxy or a load balancer, with a
  certificate for that name
- An SMTP server. OathID sends the email codes through it.
- Access to one of the two registries of the images. The images are public, and they
  have the same digests and tags in the two registries:
  - GitHub Container Registry: `ghcr.io/oathid/oathid`, `ghcr.io/oathid/account-ui` and
    `ghcr.io/oathid/admin-ui`
  - Docker Hub: `docker.io/oathid/oathid`, `docker.io/oathid/account-ui` and
    `docker.io/oathid/admin-ui`

  The examples in this guide use `ghcr.io`. To use Docker Hub, replace `ghcr.io/oathid`
  with `docker.io/oathid` in the image names.

## The parts of the stack

| Service | Image | Function |
|---|---|---|
| `postgres` | `postgres:17` | The database. It is the only stateful dependency. |
| `migrate` | `ghcr.io/oathid/oathid` | Applies the database migrations, and then stops |
| `oathid` | `ghcr.io/oathid/oathid` | The server. The public listener is on port 8080, and the admin listener is on port 8081. |
| `account-ui` | `ghcr.io/oathid/account-ui` | The account app, and a proxy for the API paths `/v1`, `/oauth2`, `/.well-known` and `/health`. It is the public edge, on port 8000. |
| `admin-ui` | `ghcr.io/oathid/admin-ui` | The admin app, and a proxy for the Admin API `/admin/v1`. It is for the private network only, on port 8001. |

Each release signs its images with cosign in the two registries. Examine the signatures
before you deploy, as `docs/how-to/verify-signatures.md` in each repository tells.

The server and the UIs have separate version numbers. The
[release notes](/release-notes/_index.md) give the changes of each release.

## 1. Make the master key

The master key encrypts the signing keys and the secrets in PostgreSQL. The file holds
32 random bytes as Base64 text. The image runs as the user 65532.

```bash
openssl rand -base64 32 > master.key
```

```bash
sudo chown 65532:65532 master.key
```

```bash
sudo chmod 0400 master.key
```

Keep a copy of `master.key` in a secret store, apart from the database backups.
Without the master key, OathID cannot decrypt the signing keys in a database backup.

## 2. Write the environment file

Write the file `.env` in the folder of the Compose file. Use your own values:

```ini
POSTGRES_PASSWORD=change-me-to-a-long-random-value
OATHID_SMTP_URL=smtp://smtp.example.com:25
```

## 3. Write the Compose file

Write the file `compose.yaml`. Put the release versions that you want in the image
tags.

```yaml
name: oathid

x-oathid-env: &oathid-env
  OATHID_DATABASE_URL: postgres://oathid:${POSTGRES_PASSWORD}@postgres:5432/oathid?sslmode=disable
  OATHID_SMTP_URL: ${OATHID_SMTP_URL}
  OATHID_MASTER_KEY_FILE: /run/oathid/master.key
  OATHID_PUBLIC_ADDR: ":8080"
  OATHID_ADMIN_ADDR: ":8081"

services:
  postgres:
    image: postgres:17
    environment:
      POSTGRES_USER: oathid
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}
      POSTGRES_DB: oathid
    volumes:
      - postgres-data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U oathid -d oathid"]
      interval: 2s
      timeout: 3s
      retries: 30
    restart: unless-stopped

  migrate:
    image: ghcr.io/oathid/oathid:0.1.0
    command: ["migrate", "up"]
    environment: *oathid-env
    volumes:
      - ./master.key:/run/oathid/master.key:ro
    depends_on:
      postgres:
        condition: service_healthy
    restart: "no"

  oathid:
    image: ghcr.io/oathid/oathid:0.1.0
    command: ["serve", "--role=all"]
    environment: *oathid-env
    volumes:
      - ./master.key:/run/oathid/master.key:ro
    depends_on:
      migrate:
        condition: service_completed_successfully
    restart: unless-stopped

  account-ui:
    image: ghcr.io/oathid/account-ui:0.2.0
    environment:
      OATHID_PUBLIC_UPSTREAM: oathid:8080
    ports:
      - "127.0.0.1:8000:8000"
    depends_on:
      - oathid
    restart: unless-stopped

  admin-ui:
    image: ghcr.io/oathid/admin-ui:0.2.0
    environment:
      OATHID_ADMIN_UPSTREAM: oathid:8081
    ports:
      - "127.0.0.1:8001:8001"
    depends_on:
      - oathid
    restart: unless-stopped

volumes:
  postgres-data:
```

The two UI ports are on `127.0.0.1` only. The next step connects the public port.

## 4. Connect the TLS terminator

Send the HTTPS requests for `login.example.com` to `http://127.0.0.1:8000`. The TLS
terminator must obey these rules:

- It sends the original `Host` header. OathID finds the tenant from the host.
- It appends the address of the client to `X-Forwarded-For`. The risk engine uses
  this address.
- It does not send requests from the internet to port 8001.

The admin UI sends requests to the admin listener. Give access to port 8001 only on
your private network, for example through a VPN or an SSH tunnel.

## 5. Start the stack

```bash
docker compose up --detach --wait
```

The `migrate` service applies the migrations, and then `oathid` starts. To read the
log of the server, run this command:

```bash
docker compose logs oathid
```

## 6. Make the first API key

For the Admin API, an API key is necessary. This command makes the first key, with the
role `owner`, and writes it to the terminal one time:

```bash
docker compose run --rm oathid admin bootstrap
```

Keep the key in a secret store. The command stops with an error if an API key exists.
To make more keys, use the Admin API.

## 7. Add the tenant and the client

Use the first API key to add a tenant with the domain `login.example.com`, and a
client for your app. [Tenants and clients](tenants-and-clients.md) gives the steps.

The issuer of the tenant is then `https://login.example.com`. With an `https`
issuer, the cookies of OathID have the `__Host-` prefix and the `Secure` attribute.

## Update the stack

1. Read the release notes of the new versions.
2. Change the image tags in `compose.yaml`.
3. Get the new images:

   ```bash
   docker compose pull
   ```

4. Start the stack again:

   ```bash
   docker compose up --detach --wait
   ```

The `migrate` service applies the new migrations before the server starts.

## Make backups of the data

The state of OathID is the PostgreSQL database and the master key. Make backups of the
database with the tools of PostgreSQL, for example `pg_dump`. Keep the master key apart
from the backups of the database.

Caution: Do not run `docker compose down --volumes` on a stack with data that you
want to keep. The command removes the database volume, and all identities, clients and
keys are lost.

## Scale the server

The command `oathid serve` has the flag `--role`. The role `all` runs the listeners and
the worker in one process. For more capacity, use these roles:

- Run the role `api` in two or more containers.
- Run the role `worker` in one or more containers.

All processes use the same database and the same master key.

## Next steps

- [Observability](observability.md): metrics, traces and logs
- [Configuration](/reference/configuration.md): all environment variables
- [Security model](/concepts/security-model.md)
