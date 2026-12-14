#!/bin/sh
# Copies the user docs of the code repositories into the site, and makes the
# pages from them (tools/cmd/docsync).
#
#   scripts/sync.sh -version v0.1 [flags]   copy from the sibling checkouts, then generate
#   scripts/sync.sh generate                make the pages again from upstream/
#   scripts/sync.sh check                   fail if a generated file is not current
#
# The flags of the copy: -oathid DIR, -sdk-node DIR, -oathid-ref REF,
# -sdk-node-ref REF and -changelog-ref REF. The defaults are ../oathid and
# ../sdk-node next to this repository. Read tools/cmd/docsync/main.go.
set -eu
root=$(git rev-parse --show-toplevel)
case "${1:-}" in
  generate | check)
    command=$1
    shift
    ;;
  *) command=pull ;;
esac
exec go -C "$root/tools" run ./cmd/docsync "$command" -root "$root" "$@"
