# Changelog

This file gives all notable changes of the OathID documentation site.

The format obeys [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/). Each
`feat`, `fix` or `perf` commit, and each breaking change, adds an entry in the section
"Unreleased". The site has no releases at this time.

## [Unreleased]

### Added

- The documentation site with Hugo 0.172 and the Hextra theme v0.13.0: the OathID
  logo, light and dark modes, search, and English as the first language.
- `docsync`: it copies the user docs, the error pages and the OpenAPI documents from
  the code repositories. It also copies the package READMEs and the changelogs. Then it
  makes the pages from them. The API reference comes from the OpenAPI documents.
- Versions of the docs, with a search index for each version.
- The written guides: deploy with Docker Compose, tenants and clients, theming and
  translations.
- The written reference and concepts: the configuration, the architecture, the
  security model and the risk engine. Also the pages of the SDK for Node.js and of
  contributions.
- Files for AI agents: `llms.txt`, `llms-full.txt` and a Markdown version of each
  page, with absolute links. Each page has a description. The page "Docs for AI
  agents" tells how to use the files, and the button "Copy page" copies a page as
  Markdown.
- `AGENTS.md`: the rules of the repository for AI agents that change it.
- CI: the commit check, the build and the link check with lychee.
- The deploy to Cloudflare Pages, on `main` after all checks pass. The repository
  variable `DOCS_DEPLOY` turns it on.
- The accessibility check of CI. It uses the rule set `WCAG_2_2` of the IBM Equal
  Access engine, in the light and dark modes.

### Changed

- The versions of the docs obey the owner ruling of 2026-12-16. During 0.x, the site
  has only the version `latest`, at the root of the site. It comes from the newest
  release tag of `oathid/oathid`, never from `main`. `docsync` refuses a 0.x line.
  From 1.0, the site has one version for each minor line.
- The workflow "Docs sync" copies the docs of each new release each hour. It opens a
  pull request with auto-merge.

### Removed

- The version `v0.1` (the archive at `/v0.1/`) and the version menu. A request for a
  URL below `/v0.1/` gets the 404 page.

### Fixed

- The files for AI agents: a card link had the version two times in its URL. This
  occurred in a version that is not at the root of the site.
- The dark mode: the code token "error" had a light background, with a contrast of
  2.19:1. The dark mode removes that background.
- The 404 page had no link to the other pages. It has a link to the start page.
- `docsync pull`: the flags `-oathid-ref` and `-sdk-node-ref` accept only the newest
  release tag of the version. Each other ref, for example `main`, stops the command
  before it copies a file. Before, such a ref put docs that have no release into the
  site. The copy also resolves each release tag only as `refs/tags/<tag>`, thus a
  different ref with the same name cannot take the place of the tag.

[Unreleased]: https://github.com/oathid/docs/commits/main
