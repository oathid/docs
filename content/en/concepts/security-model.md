---
title: Security model
description: "The security controls of OathID release 0.1, and your tasks in a deployment."
weight: 2
---

This page gives the security controls of OathID release 0.1, and your tasks in your
deployment.

## Network boundaries

| Boundary | Controls |
|---|---|
| The internet to the public listener | TLS on your terminator, CSRF tokens for browser flows, the CORS origins of each client, the [risk engine](risk-engine.md) |
| Your private network to the admin listener | A separate port. API keys with roles. |
| `oathid` to PostgreSQL | The database URL that you give. Use TLS if the database is on a different host. |
| `oathid` to your endpoints | Standard Webhooks signatures on webhooks and hooks |

Your tasks:

- Send only the public port to the internet. Keep the admin port on your private
  network.
- Make sure that your TLS terminator sends the original `Host` header, and appends the
  client address to `X-Forwarded-For`.

## Sign-in methods

Release 0.1 has two sign-in methods:

- **Passkeys** (WebAuthn). The browser and the device do the cryptography. The relying
  party ID of a tenant is the host of its issuer, unless you set a different value.
- **Email codes.** A code has 6 digits and a short lifetime. The default lifetime is 10
  minutes. If the count of incorrect codes is too high, the risk engine locks the email-code method
  of that identity for some time.

Release 0.1 has no passwords. The first step of a sign-in gives the same response for
a known and an unknown email address. Thus an attacker cannot learn if an account
exists.

## Tokens

- Each tenant has its own signing keys. The JWKS endpoint publishes the current key,
  the next key and the previous key. Thus your APIs get a new key before OathID uses
  it.
- OathID signs the ID tokens with RS256.
- Access tokens are JWTs in the profile of RFC 9068 (`typ` is `at+jwt`). Your APIs
  can validate them with the JWKS of the tenant, without a call to OathID.
- OathID accepts each refresh token one time only. Each refresh gives a new refresh
  token. If a used refresh token comes back, OathID revokes all tokens of that
  session.
- Each authorization request must use PKCE with `S256`. OathID supports the grants
  `authorization_code`, `refresh_token` and `client_credentials` only.
- A confidential client can use `private_key_jwt`. OathID refuses a client assertion
  that it accepted before.

## Sessions and cookies

The session is on the server, in PostgreSQL. The cookies of OathID are `HttpOnly` and
`SameSite=Lax`. With an `https` issuer, they also have the `Secure` attribute and the
`__Host-` prefix.

## Secrets at rest

- The master key encrypts the private signing keys and the secrets in the database,
  with AES-256-GCM. Keep the master key apart from the database backups.
- OathID keeps only a hash of each API key. It shows a new API key or a new client
  secret one time only.

## The admin side

For each Admin API request, an API key with a role is necessary: `owner`, `tenant_admin`,
`support_agent` or `auditor`. Each change through the Admin API writes an audit event with the actor, the
action and the target. An audit event contains no traits of the identity.

## Logs

The logs are JSON. They contain no personal data: no email addresses, no phone
numbers, no codes and no tokens. Each log line of a request has the trace ID.

## Releases

Each release of the server has SBOMs and checksums. The images are in
`ghcr.io/oathid`.

## Report a vulnerability

Do not open a public issue. Read `SECURITY.md` in the repository `oathid/oathid`.
