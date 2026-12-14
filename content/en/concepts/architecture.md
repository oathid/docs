---
title: Architecture
description: "The parts of OathID, its listeners, its flows and its tenants."
weight: 1
---

OathID is a customer identity server. Your customers sign in to your web and mobile
apps through it. You run it on your own infrastructure, also at sites without an
internet connection.

## The parts

| Part | Function |
|---|---|
| `oathid` | One Go binary. It runs the flows, issues the tokens and keeps the identity data. |
| PostgreSQL | The only stateful dependency. It holds all data: tenants, identities, sessions, flows, keys and the outbox. |
| Account UI | The user-facing app: sign-in, registration, verification and the error screen. It uses only the Flow API. |
| Admin UI | The app for your staff. It uses only the Admin API. |
| Your apps | They sign in their users with OpenID Connect, or they show their own screens with the Flow API. |

The server renders no screens. Thus each UI is a separate app with its own image and
its own releases. You can use the first-party UIs as they are, change a copy, or
replace them with your own UI.

## Two listeners

`oathid` has two HTTP listeners on two ports:

| Listener | Default port | Contents | Network |
|---|---|---|---|
| Public | 8080 | The Flow API, OAuth 2.1 and OpenID Connect, the health endpoints | The internet, behind TLS |
| Admin | 8081 | The Admin API and the Prometheus metrics | Your private network only |

The public listener finds the tenant from the `Host` header of each request.

## Roles of a process

The flag `--role` of `oathid serve` selects the work of a process:

- `api` runs the two listeners.
- `worker` delivers the emails and the webhooks from the outbox, and removes expired
  data.
- `all` does the two in one process, for a small installation.

The state of the flows and the sessions is in PostgreSQL. Thus you can run more than
one `api` process behind a load balancer.

## Flows as an API

A flow is a sign-in, a registration or a verification. The Flow API gives the current
step of a flow as a list of UI nodes:

| Node | Function |
|---|---|
| `input` | A field, for example the email address or the code |
| `button` | An action, for example "Email me a code" |
| `passkey` | A passkey ceremony, to sign in or to add a passkey |
| `text` | A message, for example "We sent a code to ..." |

A UI shows the nodes of the step and sends the values back. One generic renderer can
show each flow. Thus a new step does not make new code necessary in the UI.

A flow has one of two modes:

- **Browser mode** is for web apps. The flow uses a cookie and a CSRF header.
- **Native mode** is for first-party mobile and desktop apps. The flow uses a flow
  token. At the end, the app gets an authorization code, and it changes the code for
  tokens with PKCE.

## A sign-in from a web app

1. Your app sends the browser to `/oauth2/authorize`, with PKCE.
2. OathID has no session for the browser. It starts a `sign_in` flow, and sends the
   browser to the account UI with the flow ID.
3. The account UI reads the flow, shows the steps, and sends the values. The person
   uses a passkey, or an email code.
4. At the end of the flow, OathID makes a session, and sends the browser back to
   `/oauth2/authorize`.
5. OathID sends the browser to your app with an authorization code.
6. Your app gets the ID token, the access token and the refresh token at
   `/oauth2/token`.

## Tenants

A tenant is a set of identities, clients, signing keys, themes and policies with its
own issuer URL. Each table has a tenant column, and each query of the server includes
the tenant. Thus a request for one tenant cannot get the data of a different tenant.

## Events and extensions

- **Webhooks.** OathID writes each event to the outbox in the same database
  transaction as the change. The worker then delivers it to your endpoints as a
  CloudEvent, with a Standard Webhooks signature. [Events](/reference/events/_index.md)
  gives the event types.
- **Hooks.** At some points of a flow, OathID calls your HTTP endpoint and waits for
  the response, for example before a registration. [Hooks](/reference/hooks/_index.md)
  gives the contracts.
- **Audit events.** Each change and each risk decision writes an audit event. The
  Admin API gives the audit events of a tenant.

OathID runs no customer code in its process. Your logic runs in your own services,
behind the hooks and the webhooks.

## Observability

The server gives Prometheus metrics, OpenTelemetry traces and JSON logs. The logs
contain no personal data: no email addresses, no codes and no tokens. Each error
response has a trace ID. The error screen shows it as a reference for support.
[Observability](/guides/observability.md) gives the details.
