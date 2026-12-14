---
title: Tenants and clients
description: "Add a tenant and the clients of your apps with the Admin API."
weight: 30
---

This guide adds a tenant and the clients of your apps with the Admin API.

A tenant is a set of identities, clients, signing keys, themes and policies with its
own issuer URL. The identities of a tenant stay in that tenant. A client is one app
that signs in its users through a tenant.

## Before you start

- An API key with the role `owner`. [Deploy with Compose](deploy-compose.md) makes the
  first key. The stack of the [quickstart](/get-started/quickstart.md) has the key
  `oak_dev_local_only_0000000000000000`.
- Access to the Admin API on the admin listener. The admin UI also sends the path
  `/admin/v1` to it.

Set two variables in your shell. Use the address of your admin UI and your key:

```bash
export OATHID_ADMIN_URL=http://127.0.0.1:8001/admin/v1
```

```bash
export OATHID_API_KEY=oak_replace_with_your_key
```

## 1. Add a tenant

Send the slug, the name and the domain of the tenant:

```bash
curl -sS -X POST "$OATHID_ADMIN_URL/tenants" \
  -H "Authorization: Bearer $OATHID_API_KEY" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: $(uuidgen)" \
  -d '{"slug": "acme", "name": "Acme", "domain": "login.example.com"}'
```

The response gives the tenant. Keep its `id`, for example
`ten_01M9S0E6ZEA3G36BCWC7S0X2BD`. OathID also makes the signing keys of the tenant.

- The issuer is `https://login.example.com`. The public listener finds the tenant from
  the `Host` header of each request.
- The `Idempotency-Key` header is optional. If the network stops a request, send it
  again with the same key. For 24 hours, OathID returns the first response again.

Use one domain for each tenant. A tenant without a domain has an issuer that ends with
`/t/{slug}`. The image `ghcr.io/oathid/account-ui` 0.2.0 does not send these paths to
the server.

## 2. Add a client for a web app

A web app that runs in the browser is a public client. It uses the authorization code
flow with PKCE, and it has no secret.

```bash
export OATHID_TENANT_ID=ten_replace_with_the_tenant_id
```

```bash
curl -sS -X POST "$OATHID_ADMIN_URL/tenants/$OATHID_TENANT_ID/clients" \
  -H "Authorization: Bearer $OATHID_API_KEY" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: $(uuidgen)" \
  -d '{
    "name": "Acme web app",
    "first_party": true,
    "token_endpoint_auth_method": "none",
    "redirect_uris": ["https://app.example.com/callback"],
    "post_logout_redirect_uris": ["https://app.example.com/"],
    "allowed_origins": ["https://app.example.com"]
  }'
```

The response gives the client ID, for example `cli_01M9S0EQTTR7D013NE9WW591N8`.

- Release 0.1 has no consent screen. Thus a client with the grant
  `authorization_code` must have `"first_party": true`. If not, the response is the
  problem `validation_failed` with the code `consent_not_supported`.
- `allowed_origins` gives the origins for CORS and for the `return_to` URL of browser
  flows.
- The default grants are `authorization_code` and `refresh_token`. The default scopes
  are `openid`, `profile`, `email` and `offline_access`.

## 3. Connect the app

Configure your OpenID Connect library with these values:

| Item | Value |
|---|---|
| Issuer, or discovery URL | `https://login.example.com`, or `https://login.example.com/.well-known/openid-configuration` |
| Client ID | The `id` of the client |
| Redirect URI | A URL of `redirect_uris` |
| PKCE | `S256`. OathID refuses an authorization request without PKCE. |
| Scopes | `openid`, and the other scopes of the app |

The [quickstart](/get-started/quickstart.md) has a sample app that signs in this way.

## Add a client for a back-end service

A service that calls your APIs with its own identity is a confidential client with the
grant `client_credentials`:

```bash
curl -sS -X POST "$OATHID_ADMIN_URL/tenants/$OATHID_TENANT_ID/clients" \
  -H "Authorization: Bearer $OATHID_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Acme back office",
    "token_endpoint_auth_method": "client_secret_basic",
    "grant_types": ["client_credentials"],
    "scopes": ["openid"]
  }'
```

The response has the `client_secret`. OathID shows the secret one time only. Keep it in
a secret store. To make a new secret, use the operation
[Rotate the secret of a confidential client](/reference/admin-api/clients.md#rotate-client-secret).

For `private_key_jwt`, send the public keys of the client in `jwks`, as a JWK Set.

## Change a tenant or a client

Each tenant and each client has a version in the `ETag` header. An update must send
that version in `If-Match`. Thus two administrators cannot overwrite the changes of
the other.

1. Read the resource. The response has the `ETag` header:

   ```bash
   curl -sS -D - -o /dev/null "$OATHID_ADMIN_URL/tenants/$OATHID_TENANT_ID" \
     -H "Authorization: Bearer $OATHID_API_KEY"
   ```

2. Send the changed fields with `PATCH` and the `ETag` value, for example `"v1"`:

   ```bash
   curl -sS -X PATCH "$OATHID_ADMIN_URL/tenants/$OATHID_TENANT_ID" \
     -H "Authorization: Bearer $OATHID_API_KEY" \
     -H "Content-Type: application/json" \
     -H 'If-Match: "v1"' \
     -d '{"settings": {"default_locale": "fr"}}'
   ```

Without `If-Match`, the response is the problem `precondition_required` (428). If the
resource changed after you read it, the response is `precondition_failed` (412). Read
the resource again. Then send the update again.

## The settings of a tenant

| Field of `settings` | Default | Function |
|---|---|---|
| `access_token_ttl_seconds` | 900 | The lifetime of an access token |
| `refresh_token_ttl_seconds` | 2592000 | The lifetime of a refresh token from the sign-in |
| `session_ttl_seconds` | 2592000 | The lifetime of a session |
| `flow_ttl_seconds` | 900 | The time to complete a flow |
| `code_ttl_seconds` | 600 | The lifetime of an email code |
| `email_from` | `OathID <no-reply@localhost>` | The sender of the emails |
| `default_locale` | `en` | The locale of a flow if the request gives no supported locale |
| `locales` | `en`, `fr`, `de` | The locales that the flows of the tenant can select |
| `webauthn.rp_id` | The host of the issuer | The relying party ID of the passkeys |
| `webauthn.origins` | The origins of the issuer and of the UI URL | The origins that the passkeys accept |

The [Admin API reference](/reference/admin-api/tenants.md) gives all fields.

## The roles of API keys

| Role | Permissions |
|---|---|
| `owner` | All operations, also on API keys and tenants |
| `tenant_admin` | All operations on the resources of the assigned tenants |
| `support_agent` | Read identities, sessions and audit events. Unlock identities and revoke sessions. |
| `auditor` | Read only |

To make an API key with a role, use the operation
[Create an API key](/reference/admin-api/api-keys.md).
