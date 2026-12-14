---
title: Theming and white-labelling
description: "Apply your colors, fonts, logo, legal links and texts to the sign-in screens."
linkTitle: Theming
weight: 40
---

This guide applies your brand to the sign-in screens: the colors, the fonts, the logo,
the legal links and the texts. You do not change the code of the UI.

## How a theme operates

1. You add a theme to a tenant with the Admin API. A theme can be the default theme of
   the tenant, or the theme of one client.
2. The UI reads the theme with the Flow API: `GET /v1/theme?client_id={client_id}`.
   The response is the theme of the client. If the client has no theme, the response
   is the default theme of the tenant. If the tenant has no theme, the response is the
   built-in theme of OathID.
3. The UI applies each token of the theme as a CSS custom property with the prefix
   `--oathid-`. For example, the token `color-primary` sets `--oathid-color-primary`.

The account app (`ghcr.io/oathid/account-ui`) and the web components of
[`@oathid/elements`](/sdk/node/elements.md) do these steps for you.

## 1. Add a theme

This example adds the default theme of a tenant. The variables are the same as in
[Tenants and clients](tenants-and-clients.md).

```bash
curl -sS -X POST "$OATHID_ADMIN_URL/tenants/$OATHID_TENANT_ID/themes" \
  -H "Authorization: Bearer $OATHID_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Acme",
    "client_id": null,
    "tokens": {
      "color-primary": "#0b5394",
      "color-primary-contrast": "#ffffff",
      "radius": "0.5rem"
    },
    "logo_url": "https://app.example.com/logo.svg",
    "legal_links": [
      {"key": "link.privacy", "text": "Privacy", "url": "https://app.example.com/privacy"}
    ]
  }'
```

For the theme of one client, set `client_id` to the ID of the client.

## 2. Make sure that the theme applies

Read the theme as the UI reads it:

```bash
curl -sS "https://login.example.com/v1/theme?client_id=$OATHID_CLIENT_ID"
```

The response has an `ETag` header and a `Cache-Control` header. A browser can keep the
theme for some time. Thus a change can show after a short delay.

## The tokens

| Token | Function |
|---|---|
| `color-primary` | The color of the primary buttons and the links |
| `color-primary-contrast` | The text on the primary color |
| `color-text`, `color-muted` | The text, and the secondary text |
| `color-background`, `color-surface` | The page, and the card of the form |
| `color-border`, `color-border-subtle` | The borders of the fields, and the other borders |
| `color-error`, `color-error-surface` | The error messages and their background |
| `color-success`, `color-success-surface` | The status messages and their background |
| `color-focus` | The focus ring |
| `font-family`, `font-family-mono` | The fonts |
| `font-size`, `line-height` | The base size of the text, and the line height |
| `radius` | The radius of the corners |
| `space-1`, `space-2`, `space-3`, `space-4`, `space-6`, `space-8` | The spacing scale |

The UI ignores a value that can start a new CSS rule, for example a value with `;`,
`{`, `}`, `<`, `>` or `url(`. A value can have a maximum of 300 characters.

## Light and dark modes

The account app follows the light mode or the dark mode of the system. In release 0.1,
a theme has one set of colors, for the light mode:

- In the light mode, the color tokens of the theme apply.
- In the dark mode, the color tokens of the theme do not apply. The dark colors of
  OathID stay, because they have the contrast of WCAG 2.2 level AA.
- The other tokens, for example the fonts and the radius, apply in the two modes.

Make sure that your colors have the contrast of WCAG 2.2 level AA. Text must have a
contrast of 4.5:1 or more with its background. For example, examine
`color-primary-contrast` on `color-primary`, and `color-primary` on `color-surface`.

## The logo

The account app shows the OathID logo. The `logo_url` of the theme replaces it. The
web components have the attributes `logo`, `logo-dark` and `logo-alt` for a default
logo. The logo of the theme also replaces that default logo.

## The texts

The `texts` of a theme replace the texts of the screens, by language and then by key.
[Translations](translations.md) gives the keys and the sequence of the texts.

## A theme for your own UI

If you build your own UI, use the package [`@oathid/theme`](/sdk/node/theme.md). It has
the tokens, the base CSS and the function `applyTheme()`. This function applies a theme
document in the same way as the account app.
