---
title: Translations
description: "How OathID selects the locale of a flow, and how you translate the screens and the emails."
weight: 50
---

This guide tells how OathID selects the language of a flow, and how you translate the
screens and the emails.

## The locale of a flow

The server is the authority for the locale. Each flow has the field `locale`, a BCP 47
tag, for example `fr-CA`. The server selects it in this sequence:

1. The OpenID Connect parameter `ui_locales` of the authorization request
2. The field `locale` of the request that starts the flow (`POST /v1/flows`)
3. The `Accept-Language` header of the browser
4. The `default_locale` of the tenant

The server uses only the locales in `settings.locales` of the tenant. The default is
`en`, `fr` and `de`. [Tenants and clients](tenants-and-clients.md) tells how to change
a tenant.

## The screens

The account app sets the attributes `lang` and `dir` of the page from the locale of the
flow. For a language that has a right-to-left script, for example Arabic or Hebrew,
`dir` is `rtl`. The CSS uses logical properties, thus the layout turns for these
languages.

To start a new flow in a language, add `locale` to the URL of the account app, for
example `/sign-in?client_id=cli_sample&locale=fr`. For a flow that exists, the app
uses the locale of the flow.

Each text on a screen has a key. The screens select the text of a key in this
sequence:

1. The text of the theme, for the language of the page
2. The translation file of the language. Release 0.1 has the English file only.
3. The text that the server sends with the label
4. The English default text
5. The key

## Translate the screens

Add the texts of your languages to the `texts` of the theme, by language and then by
key. This example gives French texts for the first step of a sign-in:

```json
{
  "texts": {
    "fr": {
      "field.identifier": "Adresse e-mail",
      "button.email_code": "Envoyez-moi un code",
      "button.passkey": "Se connecter avec une clé d'accès",
      "title.sign_in": "Connexion"
    }
  }
}
```

Send these texts with the theme. [Theming](theming.md) gives the requests. A key
of a language applies also to its regional tags. For example, the texts of `fr`
apply to `fr-CA`, and the texts of `fr-CA` replace them for that tag.

## The keys

These keys are the texts of the flows of release 0.1:

| Key | English text |
|---|---|
| `field.identifier` | `Email address` |
| `field.name` | `Name` |
| `field.code` | `Code` |
| `button.passkey` | `Sign in with a passkey` |
| `button.email_code` | `Email me a code` |
| `button.continue` | `Continue` |
| `button.resend` | `Send a new code` |
| `button.passkey_create` | `Add a passkey` |
| `button.skip` | `Not now` |
| `info.code_sent` | `We sent a code to {address}.` |
| `info.passkey_offer` | `Add a passkey to sign in faster next time.` |
| `title.sign_in` | `Sign in` |
| `title.registration` | `Register` |
| `title.verification` | `Verification` |
| `title.error` | `An error occurred` |

A text can have placeholders in braces, for example `{address}`. Keep each placeholder
as it is in your translation. The screens also have keys for errors and status
messages. The full list is in `packages/elements/src/i18n.ts` of the repository
`oathid/sdk-node`.

## The emails

The server sends each email in the locale of the flow. Release 0.1 has email templates
in English, French and German. For a locale without a template, the server uses the
template of the base language, and then the English template. For example, `fr-CA`
uses the French template.

## Test the translations

The test builds of the UIs have two pseudo-locales. They find texts without a key and
layouts that do not turn:

- `en-XA` puts each text inside `［` and `］`, with accented letters.
- `ar-XB` gives right-to-left texts and `dir="rtl"`.

The production images do not contain the pseudo-locales.
