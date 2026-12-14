---
title: SDK for Node.js
description: "Install and select the packages of the SDK for Node.js and the browser."
linkTitle: Node.js
weight: 1
---

The SDK for Node.js and the browser has three packages. They use only the public APIs
of OathID.

| Package | Contents |
|---|---|
| [`@oathid/flow`](flow/) | The TypeScript flow SDK. It starts, reads, submits and cancels flows, and does the passkey ceremonies and PKCE. It contains no UI. |
| [`@oathid/elements`](elements/) | Web components for the sign-in, registration, verification and error screens |
| [`@oathid/theme`](theme/) | The design tokens, the base CSS, the theme document type and `applyTheme()` |

Each package is one ES module with one TypeScript declaration file. The SDK has its
own version numbers. The pages of the packages give the release of the SDK that they
come from.

## Install

Each release of the SDK publishes the three packages to npmjs.com and to GitHub
Packages. On npmjs.com, the packages are public, and a token is not necessary:

```bash
npm install @oathid/flow @oathid/theme
```

Each version that the release workflow publishes to npmjs.com has a provenance
attestation. To examine the attestations of the installed packages, run this command:

```bash
npm audit signatures
```

### Install from GitHub Packages

For GitHub Packages, at `https://npm.pkg.github.com`, the package manager must have the
registry of the scope `@oathid`, and a token with the scope `read:packages`.

For npm, add these lines to `.npmrc`:

```ini
@oathid:registry=https://npm.pkg.github.com
//npm.pkg.github.com/:_authToken=${GITHUB_TOKEN}
```

For Yarn 4, add these lines to `.yarnrc.yml`:

```yaml
npmScopes:
  oathid:
    npmRegistryServer: "https://npm.pkg.github.com"
    npmAuthToken: "${GITHUB_TOKEN}"
```

Then install the packages of your app with the same `npm install` command.

## Select a package

- To show the OathID screens in your web app with your brand, use
  `@oathid/elements`. It uses the two other packages.
- To build your own screens, use `@oathid/flow` for the Flow API, and
  `@oathid/theme` for the tokens of the theme.
- To sign in to a web app with OpenID Connect only, an OathID package is not necessary.
  Use a standard OpenID Connect library. The sample app of the
  [quickstart](/get-started/quickstart.md) does this.
