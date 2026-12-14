# @oathid/flow

The TypeScript flow SDK of OathID. It contains no UI.

- Start, read, submit and cancel flows of the Flow API.
- Browser mode sends the flow cookie and the `X-OathID-CSRF` header.
- Native mode sends the `X-OathID-Flow-Token` header. `startNative()` makes the PKCE
  pair.
- The passkey functions use the JSON forms of WebAuthn Level 3. If the browser does not
  have them, the SDK converts the values. Conditional mediation shows passkeys in the
  autofill.
- An error response becomes a typed error with `code` and `traceId`.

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

## License

Apache License 2.0
