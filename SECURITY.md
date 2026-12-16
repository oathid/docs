# Security policy

This repository holds the documentation site of OathID. It has no server code.

## Report a vulnerability of OathID

Report a vulnerability of the server, the UIs or the packages as
[SECURITY.md of oathid/oathid](https://github.com/oathid/oathid/blob/main/SECURITY.md)
tells. Do not open a public issue, a discussion or a pull request for a vulnerability.

## Report a problem of this site

These problems are in the scope of this repository:

- A page tells a procedure that makes a deployment less secure than the text says.
- The site loads a script or a style from a third party.
- A build tool or a workflow of this repository has a vulnerability.

Report them privately through
[the security advisories of this repository](https://github.com/oathid/docs/security/advisories/new).
If you cannot open the link, send a private message to a maintainer in
[MAINTAINERS.md](MAINTAINERS.md).

## What occurs after a report

1. A maintainer examines the report and sends a first reply in 2 days or less. The
   reply tells you if the maintainers accept the report.
2. The maintainers prepare a correction privately. For a critical fault, the target is
   a correction in 7 days or less. They tell you the planned release date.
3. The maintainers publish a release with the correction. The changelog of the release
   gives the correction. The release notes give your name, if you want it.

Before release 1.0, the maintainers publish no security advisory and request no CVE
for a correction. The release and its changelog are the record of the correction.
From release 1.0, the maintainers also publish a GitHub security advisory and request
a CVE for each accepted vulnerability.

Do not disclose the vulnerability before the release with the correction is public.

## Safe harbor

The maintainers do not take legal action against a person who researches OathID in
good faith and obeys these rules:

- Do your research only on an installation that you own, or on an installation where
  you have permission.
- Do not read, change or delete the data of other persons. If you get access to such
  data, stop and tell the maintainers.
- Do not stop or slow a service that other persons use.
- Report the problem privately, as this policy tells, and give the maintainers the
  time to correct it before you disclose it.

A third party can take legal action against you for research that obeys these rules.
Then the maintainers tell that party that your research obeyed this policy.
