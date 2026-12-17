# OathID documentation

This repository holds the documentation site of OathID, a customer identity server with
a headless-first design. The site uses Hugo and the Hextra theme. It has no Node.js
tooling: the tools are Go programs and POSIX shell scripts.

Status: the site is live and public at <https://docs.oathid.dev/>. Each merge to
`main` deploys the site to Cloudflare Pages after all checks pass. The repository is
public.

## Requirements

- Hugo 0.172.2 or a newer version, standard edition. For example: `brew install hugo`.
- Go 1.27 or a newer version. Hugo uses Go to get the theme module. The tools in
  `tools/` are Go programs.
- For the link check: Docker
- For the accessibility check: Google Chrome or Chromium

## Commands

To show the site on your computer at <http://localhost:1313>, run this command:

```bash
hugo server
```

To install the git hooks one time, run this command:

```bash
go tool lefthook install
```

To build the site and do the checks of CI (the links and accessibility), run this
command:

```bash
scripts/check-site.sh
```

## Layout

| Path | Contents |
|---|---|
| `config/_default/` | The configuration of Hugo and of the theme. `versions.toml` and the versions block of `module.toml` are generated. |
| `content/en/` | The written pages, in English. A new language goes to `content/<lang>/`. |
| `upstream/` | Exact copies from the code repositories, with a `SOURCE` file in each folder. Do not change them by hand. |
| `generated/` | The pages that `docsync` makes from `upstream/`. Do not change them by hand. |
| `layouts/`, `assets/`, `i18n/` | The OathID changes to the theme: the brand colors, the search index of each version, the files for AI agents and the accessibility corrections |
| `static/` | The logo and the favicons |
| `tools/` | Go module: `docsync`, `a11ycheck`, `licensescan`, and the tool lefthook |
| `go.work` | Joins the Hugo module and the tools module, thus `go tool lefthook` operates at the root. Hugo does not use it. |
| `scripts/` | POSIX shell: the sync, the hooks, the checks and the changelog script |
| `.github/` | CI, Dependabot, the license policy and the pull request template |

## Pages from the code repositories

`docsync` copies these files and makes the pages from them. The API reference comes
from the OpenAPI documents, thus hand edits are not necessary.

| Source | Pages |
|---|---|
| `oathid/oathid`: `docs/how-to/*.md` | The quickstart and the guides |
| `oathid/oathid`: `docs/errors/*.md` | The error codes at `/errors/<code>/`. The server writes these URLs into each problem. |
| `oathid/oathid`: `api/openapi/*.yaml` | The Flow API, the Admin API, the events and the hooks |
| `oathid/sdk-node`: `packages/*/README.md` | The pages of the packages |
| `CHANGELOG.md` of the two repositories | The release notes |

The workflow "Docs sync" (`.github/workflows/sync.yml`) copies the sources after each
release, and one time each day ("Versions of the docs" tells how). To copy them by
hand, clone `oathid/oathid` and `oathid/sdk-node` next to this repository. Then run
this command:

```bash
scripts/sync.sh -version latest
```

The command reads the files from git, not from the working trees of the checkouts:

- The server docs come from the newest release tag of `oathid/oathid`, never from
  `main`. `main` can hold changes that have no release.
- The SDK docs come from the newest release tag of `oathid/sdk-node`, because the SDK
  has its own version line.
- The release notes come from `origin/main` of each repository.

`upstream/<folder>/SOURCE` gives the repository, the ref and the commit of each copy.
`scripts/sync.sh check` fails if a generated page does not agree with `upstream/`. The
pre-commit hook and CI run it.

## Files for AI agents

The site gives its text in forms that AI agents and tools can read. The page
[Docs for AI agents](content/en/get-started/ai-agents.md) tells users how to use them.

| File | Template | Contents |
|---|---|---|
| `/llms.txt` | `layouts/home.llms.txt` | The index of the pages (proposal at llmstxt.org), with the OpenAPI documents |
| `/llms-full.txt` | `layouts/home.llmsfull.txt` | All pages of the version in one Markdown file |
| `/<page>.md`, `/<section>/index.md` | `layouts/page.markdown.md`, `layouts/section.markdown.md` | The Markdown version of each page, with absolute links |

The shortcodes have Markdown templates in `layouts/_shortcodes/*.markdown.md` and
`*.llmsfull.txt`. Each page has a `description` in its front matter. `docsync` writes
it for the generated pages. `scripts/check-agent-files.sh` makes sure that each link
in these files goes to a file of the build.

## Versions of the docs

The owner gave these rules on 2026-12-16:

- During 0.x, the site has only the version `latest`, at the root of the site. It
  comes from the newest release tag of `oathid/oathid`. The folder is
  `upstream/latest`. The command `scripts/sync.sh` refuses a 0.x line.
- From 1.0, the site has one version for each minor line, for example `v1.0` and
  `v1.1`. Each line comes from its newest release tag. The folder is
  `upstream/vX.Y`, and the newest line is at the root of the site.

At this time, the tools have only the 0.x part. From the first 1.0 release,
`scripts/sync.sh -version latest` stops with an error, and the workflow "Docs sync"
stops with it. Then the maintainers change the site to the 1.0 rules: they copy each line with
`scripts/sync.sh -version vX.Y`, and remove `upstream/latest`.

The release workflows of `oathid/oathid` and `oathid/sdk-node` start the workflow "Docs
sync" with a `repository_dispatch` of the type `oathid-release` or `sdk-node-release`.
A schedule also starts it each day, as a fallback for a missed dispatch. If the copy
is different from `main`, the workflow pushes the branch `docs/sync-latest` and opens
a pull request with auto-merge. CI does the checks, and the merge deploys the site. The workflow uses the GitHub App of the
project, because a pull request of `GITHUB_TOKEN` starts no CI. Without the app, the
workflow gives a notice and does nothing.

- To remove a version, remove its folder in `upstream/`, and run
  `scripts/sync.sh generate`.

The written pages in `content/en/` apply to all versions. A page can give its versions
in its front matter (`sites.matrix.versions`).

## Changes to the theme

Hextra v0.13.0 is a pinned Hugo module in `go.mod`. These files of the theme have an
OathID copy with a small change. Each file starts with a comment that gives the change.
When you update Hextra, copy each new file and apply the change again.

| File | Change |
|---|---|
| `layouts/_partials/scripts/search.html` | One search index for each version |
| `layouts/_partials/utils/icon.html` | Decorative icons have `aria-hidden` |
| `layouts/_partials/theme-toggle.html` | The accessible name contains the label on the screen |
| `layouts/_partials/components/search-trigger.html` | The accessible name is the label on the screen |
| `layouts/_partials/components/codeblock-copy-button.html` | The icons of the copy button have `aria-hidden` |
| `layouts/_partials/sidebar.html` | The sidebar landmark has a label |
| `layouts/_partials/components/page-context-menu.html` | The accessible name of the button "Copy page" is the label on the screen |
| `layouts/home.llms.txt`, `layouts/page.markdown.md`, `layouts/section.markdown.md` | The files for AI agents, with links to the Markdown versions |
| `layouts/404.html` | The page has a title and a link to the start page |
| `assets/css/custom.css` | The brand colors, and code colors with a contrast of WCAG 2.2 level AA |

## Changes to main

A ruleset protects `main`. It refuses direct pushes, force pushes and the deletion of
the branch. Each change goes through a pull request:

1. Make a branch from `main`, and push it.
2. Open a pull request. CI runs the checks.
3. When the six checks of the ruleset pass, merge the pull request with the merge method
   "merge".

The checks of the ruleset are the CI jobs "Commit messages, DCO and tracked files", "Go tools,
generated pages and licenses", "Build the site (hugo --minify)", "Workflow lint
(actionlint)", "Accessibility check (WCAG 2.2 AA)" and "Link check (lychee and the files
for agents)". The ruleset uses these names. Tell the maintainers before you rename one
of these jobs.

## CI

| Job | Contents |
|---|---|
| Commit messages, DCO and tracked files | Conventional Commits and the DCO sign-off of each commit, the changelog check (record 0022), no JavaScript files, no design documents |
| Workflow lint | actionlint |
| Go tools, generated pages and licenses | `go vet`, `go test`, `docsync check`, the license scan |
| Build the site | `hugo --minify`. The site goes up as the artifact `site`. |
| Link check | lychee on the artifact: the internal links and the anchors. Also the links of the files for AI agents. |
| Accessibility check | `a11ycheck` on each page, in the light and dark modes, with the rule set `WCAG_2_2` of the IBM Equal Access engine |
| Deploy to Cloudflare Pages | On `main` only, after all checks pass, if `DOCS_DEPLOY` is `true`. wrangler, a Node.js tool, runs only in this job. |

These repository variables and secrets control the build and the deploy:

| Name | Kind | Function |
|---|---|---|
| `DOCS_BASE_URL` | Variable | The base URL of the site, for example `https://docs.oathid.dev/`. Without it, the build uses `http://localhost:1313/`. |
| `DOCS_DEPLOY` | Variable | Set it to `true` to start the deploy job. |
| `CLOUDFLARE_ACCOUNT_ID` | Variable | The ID of the Cloudflare account |
| `CLOUDFLARE_PAGES_PROJECT` | Variable | The name of the Pages project. The default is `oathid-docs`. |
| `CLOUDFLARE_API_TOKEN` | Secret | An API token with the permission "Cloudflare Pages: Edit" for the account |
| `OATHID_APP_CLIENT_ID` | Variable | The client ID of the GitHub App of the project, for the workflow "Docs sync" |
| `OATHID_APP_PRIVATE_KEY` | Secret | The private key of that app. The app must have an installation for this repository, with write access to the contents and the pull requests. |

To deploy without a new commit, start the workflow by hand:

```bash
gh workflow run CI --repo oathid/docs --ref main
```

## Languages

English is the first language (record 0020). To add a language:

1. Add the language to `config/_default/languages.toml`.
2. Add the pages to `content/<lang>/`.
3. Add the texts of the interface to `i18n/<lang>.yaml`. Hextra has the texts of the
   theme for many languages.
4. Add a content mount for `content/<lang>/` to `config/_default/module.toml`.

## Licenses

| Path | License |
|---|---|
| `content/`, `i18n/` | [CC-BY-4.0](LICENSE-DOCS). The CNCF charter gives this license to documentation. |
| `upstream/`, `generated/` | The license of the source repository: Apache-2.0. Each page gives its source. |
| All other files | [Apache-2.0](LICENSE) |

The dependencies use only licenses on the allowlist: Apache-2.0, MIT, BSD and ISC.
`.github/license-policy.json` lists them.

## Contribute

Read [CONTRIBUTING.md](CONTRIBUTING.md). Each commit obeys Conventional Commits and has
a DCO sign-off.
