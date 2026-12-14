#!/bin/sh
# pre-push: build the site into a temporary folder, if Hugo is installed.
# Without Hugo, the hook gives a notice and passes. CI builds the site again.
set -eu
root=$(git rev-parse --show-toplevel)
if ! command -v hugo >/dev/null 2>&1; then
  echo "pre-push: Hugo is not installed. The build check did not run." >&2
  exit 0
fi
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
hugo --source "$root" --minify --quiet --destination "$out"
echo "pre-push: the site builds."
