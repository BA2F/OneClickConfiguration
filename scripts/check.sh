#!/bin/sh
set -eu

project_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$project_dir"

unformatted=$(gofmt -l $(find cmd internal -type f -name '*.go'))
[ -z "$unformatted" ] || {
  printf 'Go files need formatting:\n%s\n' "$unformatted" >&2
  exit 1
}
go test ./...
go vet ./...
go run ./cmd/oneclick --data-dir . --list >/dev/null
find bootstrap.sh scripts lib modules assets/external -type f \( -name '*.sh' -o -path '*/wrappers/systemctl' \) -exec sh -n {} \;
git diff --check
printf '%s\n' 'all checks passed'
