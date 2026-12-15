#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

# requires https://github.com/fullstorydev/grpcurl
# protodump requires:
#   go install github.com/arkadiyt/protodump/cmd/protodump@latest
grpc_endpoint="192.168.100.1:9200"

previous_version=""
if [[ -f VERSION ]]; then
  previous_version=$(cat VERSION)
fi
dish_version=$(grpcurl -plaintext -d '{"get_status":{}}' "$grpc_endpoint" SpaceX.API.Device.Device/Handle |
  jq -er '.dishGetStatus.deviceInfo.softwareVersion')

if [[ ! "$dish_version" =~ ^[a-zA-Z0-9][a-zA-Z0-9._-]*$ ]]; then
  echo "Invalid firmware version: $dish_version" >&2
  exit 1
fi

stage=$(mktemp -d ./.capture.XXXXXX)
trap 'rm -rf "$stage"' EXIT
grpcurl -plaintext -protoset-out "$stage/dish.protoset" "$grpc_endpoint" describe SpaceX.API.Device.Device
go run ./cmd/protoset manifest "$stage/dish.protoset" > "$stage/VERSION"
protodump -file "$stage/dish.protoset" -output "$stage/proto/"

archive="protoset/$dish_version"
mkdir -p "$archive"
mv "$stage/dish.protoset" "$stage/VERSION" "$archive/"

# Follow observed transitions, including rollbacks, regardless of release dates.
if [[ "$previous_version" != "$dish_version" && -n "$previous_version" ]]; then
  go run ./cmd/protoset diff "$previous_version" "$dish_version" > "$stage/diff.md"
  mv "$stage/diff.md" "$archive/from-$previous_version.md"
  echo "Wrote $archive/from-$previous_version.md"
fi

rm -rf proto/
mv "$stage/proto" proto
echo "$dish_version" > VERSION
