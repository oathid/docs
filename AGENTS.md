# Instructions for AI agents

This file is for AI agents that change the code or the text of this repository. The human rules are in
[CONTRIBUTING.md](CONTRIBUTING.md).

## Rules

- Do not push to `main`. A ruleset refuses direct pushes. Make a branch, push it, and
  open a pull request. Merge it with the merge method "merge" only after the six
  checks of the ruleset pass. The README gives the names of the checks.
- Do not rename a CI job without the maintainers. The ruleset uses the job names.
- Do not change the files in `upstream/` or `generated/` by hand. Change the source in
  `oathid/oathid` or `oathid/sdk-node`. After its release, the workflow "Docs sync"
  copies it. To copy it by hand, run `scripts/sync.sh -version latest`.
- Do not change `config/_default/versions.toml` or the versions block of
  `config/_default/module.toml`. `docsync` writes them.
- During 0.x, the site has only the version `latest`. Do not add a version folder in
  `upstream/` other than `latest`. The README gives the rules of the versions.
- Do not add `.js`, `.mjs` or `.cjs` files, and do not add Node.js tooling. The tools are
  Go programs in `tools/` and POSIX shell scripts in `scripts/`.
- Do not load scripts, styles or fonts from a third party in the site.
- Do not add design documents. They are never tracked.
- Write all prose in ASD-STE100 Simplified Technical English.
- Give only facts that the code or the OpenAPI documents confirm. Do a test of each
  command that a page gives.
- Each commit obeys Conventional Commits and has a DCO sign-off (`git commit -s`). A
  `feat`, `fix` or `perf` commit adds an entry to `CHANGELOG.md`.

## Commands

| Task | Command |
|---|---|
| Show the site | `hugo server` |
| Copy the sources again | `scripts/sync.sh -version latest` |
| Make the pages again from `upstream/` | `scripts/sync.sh generate` |
| Go tests and the check of the generated pages | `scripts/hooks/go-checks.sh` |
| Build, links and accessibility | `scripts/check-site.sh` |
| License scan | `scripts/hooks/license-scan.sh` |

## Where the parts are

- The written pages: `content/en/`
- The generator of the pages: `tools/cmd/docsync/`
- The accessibility check: `tools/cmd/a11ycheck/`
- The changes to the Hextra theme: `layouts/` and `assets/css/custom.css`. The README
  lists each changed file of the theme.
- The files for AI agents on the site: `layouts/home.llms.txt` (`llms.txt`),
  `layouts/home.llmsfull.txt` (`llms-full.txt`), `layouts/page.markdown.md` and
  `layouts/section.markdown.md` (the Markdown version of each page)
