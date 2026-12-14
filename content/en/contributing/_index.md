---
title: Contributing
description: "How to contribute to OathID and to these docs."
weight: 8
---

OathID is open source. It uses the Apache License 2.0. Each repository accepts
contributions.

| Repository | Contents |
|---|---|
| `oathid/oathid` | The server, the OpenAPI documents, the how-to guides and the error pages |
| `oathid/sdk-node` | The Node.js packages and the first-party UIs |
| `oathid/docs` | This site |

Read `CONTRIBUTING.md` in the repository before your first pull request.

## Rules for all repositories

- Each commit message obeys [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/).
- Each commit has a Developer Certificate of Origin sign-off. Use `git commit -s`.
  The project uses no CLA.
- A `feat`, `fix` or `perf` commit adds an entry to `CHANGELOG.md`, in the format of
  [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/).
- The text of the docs obeys ASD-STE100 Simplified Technical English.

## Change a page of this site

Each page has the link "Edit this page". The link goes to the source of the page:

- A written page is in `content/en/` of `oathid/docs`.
- The quickstart, the guide to observability and the error pages are in `docs/` of
  `oathid/oathid`.
- The pages of the APIs, the events and the hooks come from the OpenAPI documents in
  `api/openapi/` of `oathid/oathid`.
- The pages of the packages are the READMEs in `packages/` of `oathid/sdk-node`.
- The release notes are the files `CHANGELOG.md` of the two code repositories.

Change a copied page in its code repository. After the merge, a maintainer of the
docs copies the change into this site with `scripts/sync.sh`.

## Report a vulnerability

Do not open a public issue. Read `SECURITY.md` in the repository `oathid/oathid`.

## Code of conduct

The project follows the
[CNCF Code of Conduct](https://github.com/cncf/foundation/blob/main/code-of-conduct.md).
