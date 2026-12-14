---
title: Risk engine
description: "The decisions, the rules and the cause codes of the risk engine."
weight: 3
---

The risk engine examines each submit of a flow step. It also acts when a used refresh
token comes back. It uses only signals in your own database. Thus it operates also at sites without an
internet connection, and it sends no data to a third party.

## Decisions

Each decision has one action:

| Action | Result |
|---|---|
| `allow` | The request continues. |
| `delay` | The request continues, but the response is slower. The default delay is 1500 ms. |
| `block` | The request stops with HTTP 429, the problem [`rate_limited`](/errors/rate_limited.md) and a `Retry-After` header. |

If more than one rule applies, the strongest action wins: `block`, then `delay`, then
`allow`. Each rule that applies adds its cause code to the decision.

## Rules and cause codes

| Cause code | Signal | Default policy |
|---|---|---|
| `ip_velocity` | Flow submits from one IP address | In 300 seconds: `delay` from 30, `block` from 60 |
| `identifier_velocity` | Flow submits for one identifier | In 900 seconds: `delay` from 6, `block` from 12 |
| `ip_identifiers` | Different identifiers from one IP address | In 600 seconds: `delay` from 5, `block` from 10 |
| `code_guessing` | Incorrect email codes for one identity | A lock of 900 seconds from the fifth incorrect code |
| `refresh_token_reuse` | A refresh token that was used before | Always `block`, and OathID revokes the tokens of the session |

### The lock after code guesses

If the count of incorrect codes is too high, the risk engine locks the email-code
method of that identity. The
response is HTTP 429 with the problem [`email_code_locked`](/errors/email_code_locked.md).
A sign-in with a passkey stays possible. An administrator can remove the lock early
with the operation `POST /admin/v1/tenants/{tenant_id}/identities/{identity_id}/unlock`.

## The client address

The IP rules use the address of the client. OathID reads `X-Forwarded-For` from the
right, and uses the first address that is not a loopback address or a private address.
Thus your proxy must append the client address to `X-Forwarded-For`.

## Change the policy

Each tenant has one risk policy. Use the Admin API to read it and to replace it:

- [Read the risk policy](/reference/admin-api/risk.md)
- `PUT /admin/v1/tenants/{tenant_id}/risk-policy` with all the rules

Each rule has a window in seconds, a `delay_threshold` and a `block_threshold`. The
count of the signals in the window selects the action.

## Monitor the decisions

- Each decision that is not `allow` writes the audit event `risk.decision`, with its
  cause codes.
- The worker sends the event `oathid.risk.decision` to your webhook endpoints. Your
  SIEM can use it.
- The metrics give the decisions by action and by cause.
