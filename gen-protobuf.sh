#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

dish_version=$(cat VERSION)
echo "$dish_version"
module=$(go list -m)
stage=$(mktemp -d ./.pkg.XXXXXX)
trap 'rm -rf "$stage"' EXIT
mkdir "$stage/pkg"

go run ./cmd/protoset generate "protoset/$dish_version/dish.protoset" "$stage/pkg" "$module/pkg"

rm -rf ./pkg
mv "$stage/pkg" ./pkg

echo "Testing"
go test ./...
