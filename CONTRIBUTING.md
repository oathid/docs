# Contributing

This page gives the rules of this repository for contributions to the OathID
documentation. The rules of the project are in
[CONTRIBUTING.md of oathid/oathid](https://github.com/oathid/oathid/blob/main/CONTRIBUTING.md).

## Before you start

1. Install the tools in the [README](README.md): Hugo and Go.
2. Install the git hooks:

   ```bash
   go tool lefthook install
   ```

3. Start the site on your computer:

   ```bash
   hugo server
   ```

## Where to change a page

Each page has the link "Edit this page". It opens the source of the page.

- A written page is in `content/en/`. Change it in this repository.
- A copied page comes from a code repository. These pages are the quickstart, the
  guides in `docs/how-to/`, the error pages and the API reference. The package pages
  and the release notes are also copied pages. Change a copied page in its code
  repository. The site shows the change after the next release of that repository:
  the workflow "Docs sync" copies it. To copy it by hand, run
  `scripts/sync.sh -version latest` here, and commit `upstream/`, `generated/` and the
  generated configuration together.

Do not change the files in `upstream/` or `generated/` by hand. The pre-commit hook
and CI fail if a generated file does not agree with `upstream/`.

## Writing rules

- Write all text in ASD-STE100 Simplified Technical English. The maintainers do a check
  of each changed page with this STE linter, and correct all errors:

  ```bash
  python3 ~/.claude/skills/asd-ste100/scripts/ste_lint.py --terms ~/.claude/skills/asd-ste100/assets/software-terms.txt content/en/guides/theming.md
  ```

- Give only facts that the code or the API documents confirm. Do a test of each
  command.
- Use relative links to other pages with the `.md` extension, for example
  `[Theming](/guides/theming.md)`. Hugo then finds the page in the same version.
- Do not add JavaScript files, and do not load scripts, styles or fonts from a third
  party.

## Commits

- Each commit message obeys [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/),
  for example `docs(guides): add the backup procedure`.
- Each commit has a DCO sign-off. Use `git commit -s`. The project uses no CLA.
- A `feat`, `fix` or `perf` commit, or a breaking change, adds an entry to the section
  "Unreleased" of [CHANGELOG.md](CHANGELOG.md) (record 0022).

## Pull requests

A ruleset protects `main`. It refuses direct pushes. Each change goes through a pull
request:

1. Make a branch from `main`:

   ```bash
   git switch -c docs/my-change origin/main
   ```

2. Commit with a sign-off, and push the branch.
3. Open a pull request. CI runs the checks.
4. When the six checks of the ruleset pass, a maintainer merges the pull request with the
   merge method "merge". Each merge to `main` deploys the site.

## Checks before a pull request

Run the checks of CI on your computer:

```bash
scripts/check-site.sh
```

The script builds the site, does the link check with lychee in Docker, and does the
accessibility check with Chrome. Each page must pass WCAG 2.2 level AA in the light mode
and in the dark mode.

## Dependencies

A new dependency must have a license on the allowlist: Apache-2.0, MIT, BSD or ISC.
Add each new tool or Hugo module to `.github/license-policy.json`. The license scan of
CI fails if a Hugo module has no entry.
