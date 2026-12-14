---
title: Configuration
description: "The commands, the roles, the environment variables and the telemetry variables of the server."
weight: 5
---

The server `oathid` reads its configuration from environment variables. The tenants,
the clients and the policies are data in the database. The Admin API changes them.

## Commands

| Command | Function |
|---|---|
| `oathid serve [--role=all\|api\|worker] [--seed-dev]` | Runs the server. The default role is `all`. |
| `oathid dev` | Runs the role `all` with the development data. Only for a local computer. |
| `oathid migrate up` | Applies the database migrations. You can run it again: it applies only the pending migrations. |
| `oathid admin bootstrap [--name=NAME]` | Makes the first API key with the role `owner`, and writes it to the terminal. It stops with an error if an API key exists. |
| `oathid version` | Writes the version, the commit and the build date. |

`oathid serve` also applies the pending migrations when it starts. A lock in the
database makes sure that only one process applies them.

## Roles

| Role | Work |
|---|---|
| `all` | The listeners and the worker in one process |
| `api` | The public listener and the admin listener |
| `worker` | The delivery of the emails and the webhooks from the outbox, and the removal of expired data |

## Environment variables

| Variable | Default | Function |
|---|---|---|
| `OATHID_DATABASE_URL` | `postgres://oathid:oathid@localhost:5432/oathid?sslmode=disable` | The URL of the PostgreSQL database |
| `OATHID_MASTER_KEY_FILE` | None | The file with the master key: 32 bytes as Base64 text on one line, as 64 hexadecimal characters, or as raw bytes. `serve` stops with an error without it. |
| `OATHID_SMTP_URL` | None | The URL of the SMTP server, for example `smtp://mailpit:1025`. Without it, `serve` keeps the emails in the outbox, and `oathid dev` writes them to the console. |
| `OATHID_PUBLIC_ADDR` | `:8080` | The address of the public listener: the Flow API, OAuth 2.1 and OpenID Connect |
| `OATHID_ADMIN_ADDR` | `:8081` | The address of the admin listener: the Admin API and the metrics |
| `OATHID_LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |
| `OATHID_DEV_ADMIN_KEY` | None | Development only. With `--seed-dev`, an API key with the role `owner` and this value. It must start with `oak_`. |

The master key encrypts the signing keys and the secrets in the database. Keep the
same key for the life of the database.

## Telemetry

The admin listener gives the Prometheus metrics at `/metrics`. Traces use OpenTelemetry
with OTLP over HTTP. Without an endpoint, the server sends no traces.

| Variable | Function |
|---|---|
| `OTEL_EXPORTER_OTLP_ENDPOINT` | Send the traces to this URL |
| `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` | The same, for the traces only |
| `OTEL_SERVICE_NAME` | The service name of the traces. The default is `oathid`. |
| `OTEL_RESOURCE_ATTRIBUTES` | More resource attributes, as `key=value` pairs separated by commas |
| `OTEL_TRACES_SAMPLER` | The sampler, for example `parentbased_traceidratio` |

[Observability](/guides/observability.md) gives the metrics, the alerts and the
dashboard.

## Health endpoints

| Path | Listener | Function |
|---|---|---|
| `/health/live` | Public | The process operates. |
| `/health/ready` | Public | The process can serve requests. |

## The development data

`--seed-dev` and `oathid dev` add these items to the database:

- The tenant `dev`, with the issuer `http://localhost:8000`
- The public client `cli_sample`, with the redirect URI `http://localhost:3001/callback`
- The WebAuthn relying party ID `localhost`
- If `OATHID_DEV_ADMIN_KEY` is set, the API key `key_dev` with that value

Do not use these flags in production.

## The UI images

| Image | Variable | Default | Function |
|---|---|---|---|
| `ghcr.io/oathid/account-ui` | `OATHID_PUBLIC_UPSTREAM` | `oathid:8080` | The public listener. The image listens on port 8000. |
| `ghcr.io/oathid/admin-ui` | `OATHID_ADMIN_UPSTREAM` | `oathid:8081` | The admin listener. The image listens on port 8001. |
