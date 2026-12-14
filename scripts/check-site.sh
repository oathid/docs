#!/bin/sh
# Builds the site and does the checks of CI on it: the links of the files for
# AI agents, the links of the pages (lychee, in Docker) and accessibility
# (tools/cmd/a11ycheck, with Chrome). The build goes to a temporary folder,
# because a running "hugo server" can write to public/.
#
#   scripts/check-site.sh [base URL]
set -eu
root=$(git rev-parse --show-toplevel)
cd "$root"
base=${1:-http://localhost:1313/}
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
hugo --minify --baseURL "$base" --destination "$out"
scripts/check-agent-files.sh "$out" "$base"
docker run --rm -v "$out:/site:ro" -w /site \
  lycheeverse/lychee:0.24.2@sha256:e2d19e57cf6ab037026f20b8e449a1f30d9d7f81eef4194763aab2eab20bd28d \
  --offline --include-fragments --root-dir /site --index-files index.html --no-progress '**/*.html'
go -C tools run ./cmd/a11ycheck -dir "$out"
