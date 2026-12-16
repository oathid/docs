# @oathid/elements

Lit web components for the OathID screens: sign-in, registration, verification,
account recovery, step-up, the account page, logout confirmation and errors. The components
use only the Flow API, through `@oathid/flow`.

## Example

```html
<script type="module">
  import '@oathid/elements';
</script>
<oathid-sign-in flow="flw_01JF6R"></oathid-sign-in>
```

- One generic renderer shows the nodes `input`, `button`, `passkey`, `text`, `image` and `redirect` of each
  step. Thus new code is not necessary for a new flow.
- If the nodes of a step have a `group`, the renderer shows one form for each group. A
  submit sends only the inputs of its group and the selected button.
- `<oathid-account>` is the account page. It uses the `settings` flow, `GET /v1/sessions`
  and `GET /v1/session/export`. Each group of the `settings` step is a section with a
  heading. Without a session, the component goes to the sign-in page (attribute
  `sign-in-url`). Cancel the `oathid-sign-in-required` event to stop that redirect.
- The `image` node shows the image with the text alternative of its label. If the node
  has a `value`, for example the secret of a TOTP key, the renderer also shows it as text
  with a copy button. The image source must be a base64 `data:` URL of an image or an
  `https` URL. For development, an `http` URL is permitted only on `localhost`,
  `127.0.0.1` and `[::1]`.
- A `text` node with `values` (for example the recovery codes) shows the text, then the
  values as a list in a monospace font with `translate="no"`, and one copy button. The
  button copies all values, one value on each line. The component keeps the values
  nowhere: when the step changes, they go away.
- In a step with a code field (for example the second factor), the submit of the code is
  the primary action and the first submit button. Thus Enter in the code field sends the
  code. A passkey button is then a secondary action. In such a step, the button `method`
  = `recovery_code` is also a secondary action: it sends only its value.
- `<oathid-step-up>` shows the `step_up` flow. A person with a session confirms that it
  is them with a second factor.
- The `redirect` node shows a link to the start URL of a connection (social sign-in,
  OIDC or SAML 2.0), with the label `button.connection` ("Continue with {name}") and the
  name of the connection. The link opens the URL in the same window. The node is not a
  value of a submit. The URL must be an `https` URL, or an `http` URL on `localhost`,
  `127.0.0.1` or `[::1]`. The renderer does not show a node with a different URL.
- The renderer shows no brand logos. The link has the attributes `data-provider` (for
  example `google` or `saml`) and `data-connection` (the connection ID). A theme can use
  them to add an icon. A node without a label gets the name of a provider preset, for
  example "Continue with Google". For the other providers, the text is
  `button.connection_default` ("Continue with single sign-on").
- The components are `<oathid-flow>`, `<oathid-sign-in>`, `<oathid-registration>`,
  `<oathid-verification>`, `<oathid-recovery>`, `<oathid-step-up>`, `<oathid-account>`,
  `<oathid-logout>` and `<oathid-error-screen>`.
- `<oathid-recovery>` shows the steps of the `recovery` flow. Without a flow ID and with
  `auto-start`, it starts a `recovery` flow with `client-id` and `return-to`.
- `<oathid-logout>` (`OathIDLogoutElement`) shows the step `logout` of the `logout` flow.
  "Sign out" sends `action` = `logout` and ends the session. "Cancel" sends only
  `action` = `cancel` and keeps the session. Only the end session endpoint starts a
  `logout` flow. Thus the component starts no flow, also with `auto-start`, and its end
  states do not offer "Start again". Each state without a redirect gives at least one
  of these next actions:
  - "Back", if the tab has a history.
  - The link to the account page (`account-href`), if a client is known. The signed-out
    state does not show this link.
  - Else the link to the start page (`home-href`, default `/`).
- The attribute `recovery-href` of `<oathid-sign-in>` and `<oathid-error-screen>` sets the
  link to the account recovery. The sign-in screen adds the client, the return URL and the
  locale of its flow to the link. Without the attribute, the screens show no link to the
  recovery.
- Each error state gives at least one next action: try again, start again, go back, or
  start the recovery.
- In a browser without WebAuthn, the screens show no passkey button and no text that tells
  the person to use a passkey. A step that only makes a passkey (for example
  `passkey_enroll`) shows the text `info.passkey_unsupported` in place of its texts, and
  its button `skip` becomes "Continue". The banner of `email_code_locked` shows the text
  `error.email_code_locked.no_passkey`: try again after some time, or recover the account.
  A theme with translated texts must also translate the keys `info.passkey_unsupported`,
  `info.recovery.passkey_unsupported`, `error.email_code_locked.no_passkey` and
  `error.email_code_locked.wait`.
- The components render into the light DOM. Thus browser autofill and passkey autofill
  operate as on a normal page.
- The theme of the client sets CSS custom properties with the prefix `--oathid-`.
- The attributes `logo`, `logo-dark` and `logo-alt` give a default logo. The logo of the
  theme of the tenant replaces it.
- Each text comes from a label key, with the English default text.
- The text of a result comes from the first key that exists of
  `status.complete.<flow type>.<result type>`, `status.complete.<result type>` and
  `status.complete.default`. For example, `status.complete.logout.signed_out` gives
  "You are signed out."
- The `oathid-complete` event occurs when the flow has a result. Cancel the event to
  stop the redirect.
- A sequence of `redirect` nodes shows as one group of links (`role="group"`). In the
  step `connection` of the domain routing, the link is the primary action. The screen
  opens the start URL of that step without a click only in the response of the submit of
  the step `identifier`. After "Back" or a reload, the screen reads the flow at the step
  `connection` and waits until the person selects the link.
  With `no-redirect`, the screen opens no URL without a click.

## License

Apache License 2.0
