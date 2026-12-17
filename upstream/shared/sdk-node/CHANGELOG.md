# Changelog

This file gives all notable changes of the OathID SDK for Node.js: the packages
`@oathid/flow`, `@oathid/elements` and `@oathid/theme`, and the first-party UIs.

The format obeys [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/). The
versions obey [Semantic Versioning 2.0.0](https://semver.org/spec/v2.0.0.html). Each
`feat`, `fix` or `perf` commit, and each breaking change, adds a fragment in
`changelog.d/`. The release workflow moves the fragments to the new version.

## [Unreleased]

## [0.30.0] - 2026-12-17

### Added

- Each release pushes the image of the sample app, `ghcr.io/oathid/sample-web`, and copies
  it to Docker Hub as `docker.io/oathid/sample-web`, signed as the two UI images. The
  image is for development only: it is the sample app of the quickstart stack of
  `oathid/oathid`.

## [0.29.2] - 2026-12-17

### Fixed

- Admin app: the page of a new tenant accepts an internationalized domain, for example
  `bücher.example`. The server converts the domain to its ASCII form and examines it. A
  domain that the server refuses shows its error at the field.

## [0.29.1] - 2026-12-16

### Fixed

- Admin app: the hint of a host field of a module configuration tells the outbound
  rule of the server. The server refuses a loopback, private or other special address,
  if the operator configuration does not let it use that network. It always refuses a
  link-local address.

## [0.29.0] - 2026-12-16

### Removed

- Admin app: if `GET /admin/v1/me` gives `404`, the app shows an error. The app does not
  show all actions without the role of the API key.
- Admin app: after a `404` of `GET /admin/v1/me`, the sign-in does not send
  `GET /admin/v1/tenants?limit=1`. The sign-in shows the error.
- Admin app: the identity page shows an error in the section of the credentials or of the
  sessions if that list gives `404`. The section does not go away.
- Admin app: if the read of one flow type gives an error, the flow definitions page shows
  the error. The page does not show the other flow types without that flow type.
- Admin app: the connection form uses the value of `button` of the connection as the
  server gives it. A connection without `button` does not get the value `true`.
- `@oathid/elements`: if `GET /v1/devices` gives `404`, `<oathid-account>` shows the error
  of the known devices section. The section does not go away. The section state
  `unavailable` is removed.
- `@oathid/flow`: `FlowClient.session()` gives `null` only for a `401` response. A `404`
  response throws a `ProblemError`.

## [0.28.0] - 2026-12-16

### Added

- The admin app makes OAuth clients with the authentication method `client_secret_post`.
  The form of a new client shows a hint for each method. The hint tells where the client
  sends its secret: in the HTTP Basic header or in the form body. After the create, the page
  shows the client secret one time for the two methods. The client list and the client page
  show a label for the method. For this method, the admin app must have the server release
  0.33.0 or a subsequent release.

### Fixed

- On a narrow screen, each list of values in the admin app shows each name above its value.
  The client list scrolls in its own region. Thus the client list and the client page do not
  get wider than a screen of 320 CSS px.

## [0.27.0] - 2026-12-16

### Changed

- The admin app sets the access of an API key to all tenants with the value `["*"]` of the
  Admin API. For the roles `tenant_admin`, `support_agent` and `auditor`, "All tenants" sends
  `tenant_ids` = `["*"]`, and "Selected tenants only" sends one or more tenant IDs. An owner key
  sends no tenants, because its role gives it all tenants. The form shows the errors `required`
  and `not_permitted` of the server on `tenant_ids`. The list of the keys and the new key show
  "All tenants" for `["*"]` and for an owner key, never the value `*`. They show "No tenants"
  for an empty list. A key with `["*"]` opens all tenants in the admin app. A key that is not an
  owner key and has an empty list gets no tenant. For the keys that are not owner keys, the
  admin app must have the server release 0.33.1 or a subsequent release.

## [0.26.0] - 2026-12-16

### Changed

- Each release also writes its cosign signatures to Rekor, the public transparency log
  of Sigstore. The release has `checksums.txt.bundle` with the proof of the log entry of
  `checksums.txt`. The guide `docs/how-to/verify-signatures.md` tells how to examine a
  signature with the public key and with its log entry.
- The admin app lists the tenants of the API key for the role `support_agent`, as for the
  other roles. That role gets a summary of each tenant: the ID, the slug, the name, the issuer
  and the UI URL. The overview of a tenant shows only these fields for that role, with no
  action to change or delete the tenant. The pages of the modules and of the password
  migration use all the data of a tenant, thus that role cannot open them. The start page
  with the links to the assigned tenants and the form for a tenant ID is removed. A tenant
  that the API key cannot use shows the page "Page not found", because the Admin API gives
  `404 not_found` for it. For the role `support_agent`, the admin app must have the server
  release 0.32.1 or a subsequent release.

## [0.25.0] - 2026-12-16

### Added

- The admin app starts an identity import from the directory module of a tenant (LDAP or
  Active Directory), after a confirmation that tells the effect. The job page shows the job
  as for an NDJSON file. The page shows the next action for a `409` and a `503` response.
- The new page "Password migration hook" sets the hook `migrate_credential` of a tenant: an
  HTTPS endpoint with a signing secret, or the directory module. Each save sends `If-Match`,
  and a `412` response shows the reload action. Only the roles with `updateTenant` see the form.
- The admin app shows the tenant warning `sms_smpp_plaintext`: the SMPP connector
  sends the password without encryption.

## [0.24.0] - 2026-12-16

### Added

- The step `step_up` of the account page and of the step-up screen shows a "Continue with
  {name}" link for each OIDC connection of the identity. The links are the same as on the
  sign-in screen. The screen opens the provider only after a click. After the provider, the
  screen continues the flow and shows the step message, for example
  `error.connection_failed`. The OathID server gives these links from release 0.29.0.

## [0.23.0] - 2026-12-16

### Added

- The page of a magic link keeps the client and the return URL of the preview. After the
  read of the token, the address bar has them in the query, but never the token. After a
  reload of the page, or after a link that is not valid, "Sign in" starts a new sign-in for
  that client. `<oathid-link>` has the attributes `client-id` and `return-to` for them.
- The type `LinkPreview` of `@oathid/flow` has the optional members `client_id` and
  `return_to`: the client and the return URL of the flow of the token. The OathID server
  gives them from release 0.24.0.

## [0.22.0] - 2026-12-16

### Added

- `FlowClient` has `previewLink` and `useLink` for the magic links of Preview 3
  (`POST /v1/links`). The problem `flow_expired` of a link has the `client_id` and the
  `return_to` of its flow.
- The account app has the page of a magic link, `/link#token=...`. The page reads the
  token from the fragment and removes it from the address bar. It shows the masked
  address of the server and one button that continues the sign-in on this device. A link
  that is not valid opens the sign-in page with a message and a button that starts a new
  sign-in.
- The identifier step shows the button of the magic link, and the code step shows that
  the email has a link and a code.
- The access log of the image `account-ui` has no token of a magic link and no `Location`
  header.

### Fixed

- After an incorrect password, the password field is empty. Before this change, the field
  kept the incorrect password when the server gave the same step with an error.

## [0.21.0] - 2026-12-16

### Added

- The account page shows the linked accounts (the group `connection` of the step
  `settings`) in the section "Linked accounts". Each linked account has "Remove", and each
  other connection has the link "Link {name}". The link opens the provider in the same
  window. After the return, the section shows the result, and its heading gets the focus.
- The account page shows the date of each credential in the format of the locale.

## [0.20.0] - 2026-12-16

### Added

- The admin app has a modules page for each tenant. The page shows the module of each slot
  of the interface catalog. It makes a form for the configuration of the module from its
  JSON Schema. A field for a secret is a select of the names of the tenant secrets. The save
  is a JSON Merge Patch of the tenant with `If-Match`.
- The admin app has a secrets page for each tenant. The page lists the names and the times
  of the secrets, sets a value, and deletes a secret after a confirmation. A value field
  writes only, and the page never shows a value.
- The flow definitions page offers the methods `password`, `sms_code` and `magic_link` for
  the `sign_in` and `registration` flows, and the member `profile_step`.
- The tenant page and the flow definitions pages show the warnings of the tenant, for example
  a password method without a list of breached passwords.

## [0.19.0] - 2026-12-15

### Added

- The admin app has pages for the connections of a tenant: social sign-in, OpenID Connect
  and SAML 2.0. A person lists, adds, reads, updates and deletes a connection. The page
  never shows a client secret or a private key after the save. It shows the callback URL
  with a copy button.
- A connection form sets the email domains of the connection and the button on the sign-in
  screen. A domain of a different connection shows its error on the domains field.
- The admin app has pages for the identity imports of a tenant. A person uploads an NDJSON
  file and sees the state, the counts and the lines with an error of each job. The page
  reads the job again until the job is completed.
- `@oathid/flow` supports the `redirect` node in native mode. `redirectNodes()` gives the
  connections of a step. `connectionStartUrl()` gives a safe start URL for the system
  browser, and can also examine the origin of the issuer. `completeConnection()` reads the
  return URI and submits the step `connection_return` with the one-time code and the PKCE
  verifier. After the error `connection_failed`, it reads the flow. `setCodeVerifier()`
  gives the verifier again after an app restart.
- The sign-in and registration screens show the links of the upstream providers (social
  sign-in, OIDC and SAML 2.0) as one group. The text of each link has the name of the
  provider.
- After the return from a provider, the screen reads the flow and continues: the next
  step, the result, or the message of the step `identifier`.
- The screens show the steps `connection` (domain routing), `profile` and
  `link_connection`. The screen opens the start URL of the step `connection` without a
  click only after the submit of the step `identifier`. After "Back" or a reload, the
  person selects the link.

## [0.18.0] - 2026-12-15

### Added

- The sign-in screens show the passwords and the SMS codes of Preview 3. The identifier
  field is an email address field, a phone number field or a field for the two, as the
  server sends it. The step `password` shows the identifier as a read-only username field
  and a password field with a control that shows the password. It also has a link to the
  account recovery. The step `password_create` shows the length of a new password as a
  hint. A submit hides a shown password again.
- An input node with a `hint` shows the hint below its label. The field refers to the hint
  and to its errors with `aria-describedby`.
- The account page shows the section of the password, with the buttons that set, change
  and remove a password.

## [0.17.0] - 2026-12-15

### Changed

- `@oathid/elements` shows the `redirect` node of the Preview 3 contract. The link text is
  the label `button.connection` ("Continue with {name}") with the name of the connection.
  The key `button.connection` replaces the key `button.redirect` of release 0.3.0. Move a
  translation or a theme override of `button.redirect` to `button.connection`, and use the
  placeholder `{name}`.
- The link of a `redirect` node opens its URL in the same window. It has the attributes
  `data-provider` and `data-connection`, for the icon of a theme. The renderer shows no
  brand logos. A node without a label gets the name of a provider preset, else the new
  text `button.connection_default` ("Continue with single sign-on").
- The renderer accepts an `http` URL on `[::1]` for development, in addition to
  `localhost` and `127.0.0.1`. This rule applies to the `redirect` and `image` nodes and
  to the legal links of a theme.

## [0.16.0] - 2026-12-15

### Added

- `@oathid/flow` has the types of part B of the Preview 3 contract. The generated types
  (`FlowApi`) have the steps `connection`, `connection_return`, `profile` and
  `link_connection`, the group `connection` of the step `settings` and the method
  `magic_link`. They also have the types of `POST /v1/links` (`LinkRequest`, `LinkPreview`
  and `LinkResult`), and the members `client_id` and `return_to` of `Problem`. The
  `redirect` node also occurs in native mode, and the text of `RedirectNode` tells this.
- The admin app accepts the flow method `magic_link` of the Preview 3 contract. The flow
  definition page shows its name if a flow definition has it.

## [0.15.0] - 2026-12-15

### Added

- The admin app shows only the actions that the role of the API key can do: links,
  buttons, forms and navigation items. The roles of each operation come from
  `x-oathid-roles` of the Admin API contract. The header shows the name and the role
  of the key. The Admin API continues to examine the role of each request.
- A role that can read an item, but cannot change it, sees the values of the item.
  The page does not show the edit form. An example is an auditor on the risk policy.
- The sign-in of the admin app reads `GET /admin/v1/me`. Thus a key with the role
  `support_agent` can sign in. A role that cannot list the tenants selects a tenant
  from the assigned tenants of the key, or types the ID of a tenant.

## [0.14.0] - 2026-12-14

### Added

- The admin app has pages for the themes, the risk policy, the flow definitions and the
  webhooks of a tenant. The theme page edits the light colors, the dark colors, the other
  tokens, the logo, the languages and the text overrides, and shows a preview. If the
  Admin API refuses a theme with too little contrast, the page shows each color pair with
  its contrast ratio. The webhook page sends a test event.
- Each update in the admin app sends the `ETag` of the item in `If-Match`. If a different
  person changed the item, the page keeps the input of the form and shows a reload action.
- The admin app has pages for identity schemas, signing keys and API keys. Staff list,
  create and read the schemas of a tenant. The read page shows the traits in a table and
  the JSON of the schema as nested lists that a screen reader can read. Staff see the
  current, next and previous signing keys, and rotate them after a confirmation that
  tells the effect. An owner lists, creates and revokes API keys. The app shows a new
  key one time only, with a copy button, and does not keep it.
- `@oathid/flow` has the types of part A of the Preview 3 contract. An input node can have
  a `hint`, for example the length of a new password. The generated types (`FlowApi`) have
  the steps `password` and `password_create`, the `redirect` node and the hint.
- The admin app accepts the flow methods `password` and `sms_code` of the Preview 3
  contract. The flow definition page shows their names if a flow definition has them.

### Changed

- The type `RedirectNode` of `@oathid/flow` agrees with the Preview 3 contract. `provider`
  is a string, for example `google` or `saml`. `value` is the connection ID, and
  `label.context.name` is the name of the connection. `RedirectProvider` is a string type.
  The renderer of `@oathid/elements` reads these members.

## [0.13.1] - 2026-12-14

### Fixed

- In a browser without WebAuthn, the section "Security keys" of the account page tells
  that this browser cannot use security keys (key `info.security_key_unsupported`). Before,
  the section hid its button "Add a security key" and showed nothing in its place.

## [0.13.0] - 2026-12-14

### Added

- `@oathid/flow` has the functions `listDevices()` for `GET /v1/devices` (with `cursor`
  and `limit`) and `revokeDevice(id)` for `DELETE /v1/devices/{device_id}`, and the types
  `DeviceItem` and `DevicePage`. In browser mode, `revokeDevice()` sends the CSRF token of
  the session.
- The account page has the section "Known devices", after the sessions. Each device shows
  its browser, its operating system, the date when OathID added it, and its last use. The
  device of this browser has the label "This browser". A person can revoke each device.
  The page shows a confirmation before it revokes the device of this browser. The session
  stays, and this browser then uses the shared limits for the sign-in codes of the email
  address. If the server has no device endpoints, the page shows no section.
- In a browser without WebAuthn, the section "Passkeys" of the account page tells that
  this browser cannot use passkeys. It also tells this if the person has no passkey.
- `@oathid/elements` has the English default text of the server key
  `button.use_other_method` ("Use a different method"). The server sends this key for the
  button `action` = `back` of the step `recovery_code` (oathid/oathid#151). The key
  `button.back` stays the key of the "Back" button of the UIs.

### Fixed

- After the revoke of a session on the account page, the session goes away from the list,
  also if the list does not load again. The section then shows the result of the revoke
  and the error of the list. "Show more" of the sessions does not operate during a revoke.

## [0.12.0] - 2026-12-14

### Added

- `@oathid/flow` has the type `IdentityExport`: the JSON document of
  `GET /v1/session/export`, also with the known devices. The type `Problem` has the member `max_age` of the problem
  `reauthentication_required`. The contract copy is from oathid/oathid `3bb3894`. It adds
  the `recovery` flow, the data export, the known devices and the `RateLimit` headers.
- `@oathid/elements` has the English default texts of three more message keys of the
  server: `error.code_wait` (with the value `{minutes}`), `error.token_denied` and
  `info.recovery_codes_shown`. The default text of `image.totp_qr` is the text of the
  server. A unit test makes sure that each key of the flow contract has a default text
  with the placeholders of the server text.

## [0.11.1] - 2026-12-14

### Fixed

- In a browser without WebAuthn, the screens do not tell the person to use a passkey. The
  `passkey_enroll` step tells that this browser cannot use passkeys, and gives "Continue" as
  the next action. The banner of `email_code_locked` tells the person to try again after
  some time, or to recover the account.
- A theme with translated texts must also translate the new keys `info.passkey_unsupported`,
  `info.recovery.passkey_unsupported`, `error.email_code_locked.no_passkey` and
  `error.email_code_locked.wait`.

## [0.11.0] - 2026-12-14

### Security

- The images `account-ui` and `admin-ui` have the new variable `OATHID_UI_TRUSTED_PROXIES`:
  the CIDR ranges of the load balancers in front of the image. Caddy keeps `X-Forwarded-For`
  from these peers and appends the address of the peer. Thus behind a load balancer, the
  server gets the address of each client, and one attacker cannot block the flow submits of
  all clients. Also set the load balancer in `OATHID_TRUSTED_PROXIES` of the server. The
  default value is empty, and Caddy then trusts no peer, as before.

## [0.10.0] - 2026-12-14

### Added

- The account app has the route `/logout` and the component `<oathid-logout>`. The end
  session endpoint sends the browser to this screen if the request has no `id_token_hint`.
  The screen shows the name of the app if the server gives it. "Sign out" ends the
  session, and "Cancel" keeps it. The screen does not start a `logout` flow. Without a
  flow ID, it shows a message with a next action. Each state without a redirect gives at
  least one next action: "Back", the account page, or the start page.

## [0.9.0] - 2026-12-14

### Added

- The admin app follows the light or dark mode of the system. When the Admin API refuses
  a theme with too little contrast, the form error shows each color pair with too little
  contrast, and its ratio.
- `@oathid/theme` applies the dark colors of a tenant theme (`tokens_dark`) in the dark
  mode. If the theme has no dark colors, the dark colors of OathID apply. The components
  apply the theme again when the color scheme of the system or `data-oathid-theme`
  changes. The contract is from oathid/oathid `9b6687f`.

### Changed

- Without a mode, `applyTheme` of `@oathid/theme` uses the mode of the target
  (`colorMode`). Thus the light colors of a theme do not apply in the dark mode. It also
  removes the properties of an earlier call on the same target that it does not set again.

## [0.8.0] - 2026-12-14

### Added

- The account page `/account` and the component `<oathid-account>`. The page has the
  profile, the email address, the passkeys, the second factors and the consents. It also
  has the sessions, the data export and the deletion of the account. If the nodes of a
  step have a `group`, the generic renderer shows one form for each group.
- `@oathid/flow` has `listSessions()` (`GET /v1/sessions`), `revokeSession()`
  (`DELETE /v1/sessions/{session_id}`) and `exportData()` (`GET /v1/session/export`).
  The errors `CsrfInvalidError` and `ReauthenticationRequiredError` are new. The copy of
  the contract in `openapi/` is oathid/oathid `9b6687f`, with the session endpoints.
  `signOut()` and `revokeSession()` send the `csrf_token` of `GET /v1/session` in the
  `X-OathID-CSRF` header. A custom UI must also send this header after the server makes
  it necessary.

## [0.7.0] - 2026-12-14

### Added

- New screens for the TOTP enrollment, the second factors, step-up and the recovery
  codes. The UI shows the `values` of a `text` node as a list that is not translated,
  with one copy button, and keeps them nowhere. In a step with a code field, the code
  submit is the primary action, and Enter sends the code. The component
  `<oathid-step-up>` and the route `/step-up` show the `step_up` flow. The title of each
  flow path follows the type of the flow.

## [0.6.0] - 2026-12-14

### Added

- The account app has the route `/recovery` and the component `<oathid-recovery>`. A
  person recovers the account with an email code or a recovery code, then adds a passkey.
  The sign-in screen links to the recovery (attribute `recovery-href`). Each error state
  of the sign-in flow gives a next action: try again, start again, go back, or start the
  recovery.
- Cosign signatures. Each release signs the images `ghcr.io/oathid/account-ui` and
  `ghcr.io/oathid/admin-ui` by digest, for all platforms. The release also has
  `checksums.txt` with the SHA-256 checksums of the package files, its signature
  `checksums.txt.sig`, and the public key `cosign.pub`. The signatures use a key and are
  not in the public transparency log. Thus a site without access to the internet can
  examine them. Read `docs/how-to/verify-signatures.md`.

## [0.5.0] - 2026-12-14

### Added

- `@oathid/flow` follows the Flow API contract of Preview 2 (oathid/oathid `ea48462`).
  It has the flow types `recovery`, `settings`, `step_up` and `logout`, and the result
  `signed_out`. It also has the `values` of a `text` node (for example the recovery
  codes), and the start fields `acr_values` and `max_age`. The contract test of the SDK
  does a check of each new type against the generated types.

## [0.4.0] - 2026-12-14

### Added

- The account app and `@oathid/elements` show the consent step of a third-party client.
  The screen shows the name of the client, the requested scopes as one list and the
  buttons "Allow" and "Deny". It also shows the legal links of the theme. In a language
  other than English, the texts of the standard scopes come from the translation files.
  A scope of a tenant without a key in the files shows the text of the server. "Deny" sends only its value and the hidden inputs.

## [0.3.0] - 2026-12-14

### Added

- `@oathid/flow` and `@oathid/elements` show the node types `image` and `redirect` of
  the Flow API 1.0. The `image` node shows the image with the text alternative of its
  label, and its `value` (for example the secret of a TOTP key) as text with a copy
  button. The `redirect` node shows a link to an upstream provider, with the name of the
  provider. The renderers accept only safe image sources and `https` links.

## [0.2.0] - 2026-12-14

### Added

- Each release publishes `@oathid/flow`, `@oathid/elements` and `@oathid/theme` to
  GitHub Packages (`https://npm.pkg.github.com`). Each package has its own package page.
- The image `ghcr.io/oathid/account-ui`: the account app for the public edge, on port
  8000. It sends `/v1`, `/oauth2`, `/.well-known` and `/health` to
  `OATHID_PUBLIC_UPSTREAM` (default `oathid:8080`).
- The image `ghcr.io/oathid/admin-ui`: the admin app for the private network, on port
  8001. It sends `/admin/v1` to `OATHID_ADMIN_UPSTREAM` (default `oathid:8081`).

### Removed

- The image `ghcr.io/oathid/ui`. It had the two apps in one image. Use
  `ghcr.io/oathid/account-ui` and `ghcr.io/oathid/admin-ui`. Version 0.1.0 of the
  removed image stays available.

## [0.1.0] - 2026-12-13

### Added

- `@oathid/flow`: the TypeScript flow SDK, with browser mode, native mode with PKCE,
  passkey ceremonies, typed errors, W3C trace context and the locale of a flow.
- `@oathid/elements`: the Lit web components of the sign-in, registration,
  verification and error screens, with one renderer for each type of UI node.
- `@oathid/theme`: the design tokens, the base CSS, the type and the JSON Schema of the
  theme document, and the function `applyTheme`.
- The account app and the admin app, with the OathID logo, in the image
  `ghcr.io/oathid/ui`.
- Translation keys for all texts, right-to-left layouts, and WCAG 2.2 level AA in the
  light, dark and forced-colors modes.
- Each package is one bundled ES module with one bundled declaration file.

[Unreleased]: https://github.com/oathid/sdk-node/compare/v0.30.0...HEAD
[0.30.0]: https://github.com/oathid/sdk-node/compare/v0.29.2...v0.30.0
[0.29.2]: https://github.com/oathid/sdk-node/compare/v0.29.1...v0.29.2
[0.29.1]: https://github.com/oathid/sdk-node/compare/v0.29.0...v0.29.1
[0.29.0]: https://github.com/oathid/sdk-node/compare/v0.28.0...v0.29.0
[0.28.0]: https://github.com/oathid/sdk-node/compare/v0.27.0...v0.28.0
[0.27.0]: https://github.com/oathid/sdk-node/compare/v0.26.0...v0.27.0
[0.26.0]: https://github.com/oathid/sdk-node/compare/v0.25.0...v0.26.0
[0.25.0]: https://github.com/oathid/sdk-node/compare/v0.24.0...v0.25.0
[0.24.0]: https://github.com/oathid/sdk-node/compare/v0.23.0...v0.24.0
[0.23.0]: https://github.com/oathid/sdk-node/compare/v0.22.0...v0.23.0
[0.22.0]: https://github.com/oathid/sdk-node/compare/v0.21.0...v0.22.0
[0.21.0]: https://github.com/oathid/sdk-node/compare/v0.20.0...v0.21.0
[0.20.0]: https://github.com/oathid/sdk-node/compare/v0.19.0...v0.20.0
[0.19.0]: https://github.com/oathid/sdk-node/compare/v0.18.0...v0.19.0
[0.18.0]: https://github.com/oathid/sdk-node/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/oathid/sdk-node/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/oathid/sdk-node/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/oathid/sdk-node/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/oathid/sdk-node/compare/v0.13.1...v0.14.0
[0.13.1]: https://github.com/oathid/sdk-node/compare/v0.13.0...v0.13.1
[0.13.0]: https://github.com/oathid/sdk-node/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/oathid/sdk-node/compare/v0.11.1...v0.12.0
[0.11.1]: https://github.com/oathid/sdk-node/compare/v0.11.0...v0.11.1
[0.11.0]: https://github.com/oathid/sdk-node/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/oathid/sdk-node/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/oathid/sdk-node/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/oathid/sdk-node/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/oathid/sdk-node/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/oathid/sdk-node/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/oathid/sdk-node/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/oathid/sdk-node/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/oathid/sdk-node/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/oathid/sdk-node/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/oathid/sdk-node/releases/tag/v0.1.0
