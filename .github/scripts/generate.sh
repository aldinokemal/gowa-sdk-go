#!/usr/bin/env bash
set -euo pipefail

upstream=$1
jar=$2
module_dir=$3
module_path="github.com/$GITHUB_REPOSITORY/$MAJOR"

generated=$(mktemp -d)
trap 'rm -rf "$generated"' EXIT

java -jar "$jar" generate -i "$upstream/docs/openapi.yaml" -g go -o "$generated" \
  --git-host github.com \
  --git-user-id "${GITHUB_REPOSITORY%%/*}" \
  --git-repo-id "${GITHUB_REPOSITORY#*/}/$MAJOR" \
  --additional-properties "packageName=SdkWhatsappWebMultiDevice,packageVersion=${TAG#v}" \
  --global-property apiTests=false,modelTests=false

# OpenAPI Generator serializes arrays in multipart bodies as CSV by default.
# GOWA expects a separate weekdays form value for each day.
sed -i.bak 's/\(parameterAddToHeaderOrQuery(localVarFormParams, "weekdays", r.weekdays, "", \)"csv")/\1"multi")/' "$generated"/api_*.go

mkdir -p "$module_dir"
cp "$generated"/*.go "$generated"/README.md "$generated"/go.mod "$module_dir/"
cp -R "$generated"/api "$generated"/docs "$module_dir/"
cp "$upstream/LICENCE.txt" "$module_dir/LICENSE"
printf 'GOWA tag: %s\nGOWA commit: %s\nOpenAPI version: %s\n' "$GOWA_TAG" "$SOURCE_SHA" "${TAG#v}" > "$module_dir/GOWA-SOURCE.txt"

# Earlier server tags predate recurring sends.
if rg -q 'func \(r ApiSendAudioRequest\) Weekdays\(' "$generated/api_send.go"; then
  cp .github/scripts/release_smoke_test.go "$module_dir/"
fi
(
  cd "$module_dir"
  test "$(go list -m)" = "$module_path"
  go mod tidy
  go test ./...
)
rm -f "$module_dir/release_smoke_test.go"
