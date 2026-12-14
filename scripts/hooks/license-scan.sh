#!/bin/sh
# pre-push and CI: the license scan of the dependencies (record 0003).
#
# 1. The Go modules of tools/: go-licenses (Apache-2.0) gives the license of
#    each package, and tools/cmd/licensescan compares the result with
#    .github/license-policy.json.
# 2. The Hugo modules of the site (go.mod at the root): each module must have
#    an entry in "components" of the policy, with a license on the allowlist.
set -eu
# go.work joins the two modules for the tool lefthook. The scan examines each
# module alone.
export GOWORK=off
root=$(git rev-parse --show-toplevel)
policy="$root/.github/license-policy.json"
report=$(mktemp)
modules=$(mktemp)
trap 'rm -f "$report" "$modules"' EXIT

cd "$root/tools"
go run github.com/google/go-licenses/v2@v2.0.1 report ./... --ignore github.com/oathid/docs/tools > "$report" 2>/dev/null
go list -m -f '{{.Path}} {{.Version}}' all > "$modules"
go run ./cmd/licensescan -policy "$policy" -report "$report" -modules "$modules"

cd "$root"
status=0
for module in $(go list -m -f '{{if not .Main}}{{.Path}}{{end}}' all); do
  if ! grep -q "\"module\": \"$module\"" "$policy"; then
    echo "license-scan: the Hugo module $module has no entry in \"components\" of $policy." >&2
    status=1
  fi
done
[ "$status" -eq 0 ] && echo "license-scan: the Hugo modules have an entry in the policy."
exit "$status"
