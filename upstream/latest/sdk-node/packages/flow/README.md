# @oathid/flow

The TypeScript flow SDK of OathID. It contains no UI.

- Start, read, submit and cancel flows of the Flow API.
- Browser mode sends the flow cookie and the `X-OathID-CSRF` header.
- Native mode sends the `X-OathID-Flow-Token` header. `startNative()` makes the PKCE
  pair. `completeConnection()` continues a flow after an upstream sign-in.
- The passkey functions use the JSON forms of WebAuthn Level 3. If the browser does not
  have them, the SDK converts the values. Conditional mediation shows passkeys in the
  autofill.
- An error response becomes a typed error with `code` and `traceId`.
- `listSessions()`, `revokeSession()` and `signOut()` operate on the sessions of the
  signed-in person. In browser mode, the two `DELETE` requests send the `csrf_token` of
  `GET /v1/session` in the `X-OathID-CSRF` header. `exportData()` downloads the data of
  the person.

## Example

```ts
import { FlowClient, hasErrors } from '@oathid/flow';

const client = new FlowClient({ baseUrl: 'https://login.example.com' });
let flow = await client.start({ type: 'sign_in', client_id: 'cli_sample' });
flow = await client.submit(flow, { identifier: 'ada@example.com', method: 'email_code' });
if (hasErrors(flow)) {
  // The nodes of the step contain the messages.
}
```

## Upstream sign-in in native mode

A native flow with `return_to` has one `redirect` node for each connection (social
sign-in, OIDC or SAML 2.0). `return_to` must be a redirect URI of the client: a claimed
`https` URI or a private-use URI scheme (RFC 8252).

1. Start the flow with `startNative()` and `return_to`. The client keeps the PKCE verifier
   of the flow. Also keep the flow token and the verifier in the app. The app can stop
   while the system browser shows the provider.
2. `redirectNodes(flow)` gives the connections. `connectionStartUrl(node, client.baseUrl)`
   gives the start URL if it is safe and has the origin of the issuer. Open the URL in the
   system browser, for example with `ASWebAuthenticationSession` or Custom Tabs. The flow
   goes to the step `connection_return`.
3. OathID sends the browser to `return_to` with `flow` and `code`, or with `flow` and
   `error` = `connection_failed`. Give this URI to `completeConnection()`. With a code, it
   submits `code` and `code_verifier`. With an error, it reads the flow: the step
   `identifier` has the message `error.connection_failed`.
4. If the person closes the system browser, submit `action` = `cancel` in the step
   `connection_return`.

```ts
import { FlowClient, connectionStartUrl, redirectNodes } from '@oathid/flow';

const client = new FlowClient({ baseUrl: 'https://login.example.com', mode: 'native' });
const { flow } = await client.startNative({
  type: 'sign_in',
  client_id: 'cli_app',
  return_to: 'com.example.app:/callback',
});
const [node] = redirectNodes(flow);
const url = node && connectionStartUrl(node, client.baseUrl);
if (url) {
  // openSystemBrowser() is a function of the app. It gives the return URI.
  const returnUri = await openSystemBrowser(url, 'com.example.app');
  const next = await client.completeConnection(returnUri);
}
```

After an app restart, give the values again with `setFlowToken()` and `setCodeVerifier()`.

## License

Apache License 2.0
