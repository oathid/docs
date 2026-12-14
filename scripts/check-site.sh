#!/bin/sh
# Builds the site and does the checks of CI on it: the links (lychee, in
# Docker) and accessibility (tools/cmd/a11ycheck, with Chrome).
#
#   scripts/check-site.sh [base URL]
set -eu
root=$(git rev-parse --show-toplevel)
cd "$root"
rm -rf public
hugo --minify --baseURL "${1:-http://localhost:1313/}"
docker run --rm -v "$root/public:/site:ro" -w /site \
  lycheeverse/lychee:0.24.2@sha256:e2d19e57cf6ab037026f20b8e449a1f30d9d7f81eef4194763aab2eab20bd28d \
  --offline --include-fragments --root-dir /site --index-files index.html --no-progress '**/*.html'
go -C tools run ./cmd/a11ycheck -dir "$root/public"
