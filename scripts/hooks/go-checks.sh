#!/bin/sh
# pre-push and CI: go vet and the tests of the tools module, and the check
# that the generated pages agree with upstream/.
set -eu
root=$(git rev-parse --show-toplevel)
cd "$root/tools"
go vet ./...
go test ./...
go run ./cmd/docsync check -root "$root"
