#!/usr/bin/env bash
set -euo pipefail

upstream=$1
jar=$2
module_dir=$3
module_path="github.com/$GITHUB_REPOSITORY/$MAJOR"
# An SDK-only patch keeps the original OpenAPI version in GOWA-SOURCE.txt.
package_version=${SDK_VERSION:-${TAG#v}}

# GitHub-hosted runners may not include ripgrep. Treat a failed feature
# check as an error unless grep confirmed the pattern was absent.
has_feature() {
  grep -Fq -- "$@" || {
    local status=$?
    if [[ "$status" -ne 1 ]]; then exit "$status"; fi
    return 1
  }
}

generated=$(mktemp -d)
trap 'rm -rf "$generated"' EXIT

java -jar "$jar" generate -i "$upstream/docs/openapi.yaml" -g go -o "$generated" \
  --git-host github.com \
  --git-user-id "${GITHUB_REPOSITORY%%/*}" \
  --git-repo-id "${GITHUB_REPOSITORY#*/}/$MAJOR" \
  --additional-properties "packageName=SdkWhatsappWebMultiDevice,packageVersion=$package_version" \
  --global-property apiTests=false,modelTests=false

# OpenAPI Generator serializes arrays in multipart bodies as CSV by default.
# GOWA expects a separate weekdays form value for each day.
sed -i.bak 's/\(parameterAddToHeaderOrQuery(localVarFormParams, "weekdays", r.weekdays, "", \)"csv")/\1"multi")/' "$generated"/api_*.go

# The Go generator chooses JSON even when it has already emitted form fields.
# Use multipart for both clips and commands so calls without a file keep their body.
sed -i.bak '/func (a .* ControlCallMediaExecute(/,/^}/s|"multipart/form-data", "application/json"|"multipart/form-data"|' "$generated"/api_*.go

mkdir -p "$module_dir"
if has_feature '  /devices/{device_id}/api-key/rotate:' "$upstream/docs/openapi.yaml"; then
  # A typed nil in the body interface sends JSON null. Only an empty body keeps the scopes.
  sed -i.bak '/func (a .* RotateDeviceApiKeyExecute(/,/^}/s/localVarPostBody = r.deviceApiKeyRequest/if r.deviceApiKeyRequest != nil { & }/' "$generated/api_device.go"
  cp .github/scripts/device_smoke_test.go "$module_dir/"
fi
# Gate on the server contract so a missing generated Blast operation fails the build.
if has_feature '  /send/blasts:' "$upstream/docs/openapi.yaml"; then
  # CreateFormFile always sends application/octet-stream, which GOWA rejects
  # for image and video parts. Apply the helper only to builds with Blast.
  sed -i.bak 's/w.CreateFormFile(formFile.formFileName, filepath.Base(formFile.fileName))/createUploadPart(w, path, formFile)/' "$generated/client.go"
  cp .github/scripts/blast_multipart.go .github/scripts/blast_smoke_test.go "$module_dir/"
fi
cp "$generated"/*.go "$generated"/README.md "$generated"/go.mod "$module_dir/"
cp -R "$generated"/api "$generated"/docs "$module_dir/"
cp "$upstream/LICENCE.txt" "$module_dir/LICENSE"
printf 'GOWA tag: %s\nGOWA commit: %s\nOpenAPI version: %s\n' "$GOWA_TAG" "$SOURCE_SHA" "${TAG#v}" > "$module_dir/GOWA-SOURCE.txt"

if has_feature 'func (r ApiControlCallMediaRequest) Action(' "$generated"/api_*.go; then
  cp .github/scripts/voice_smoke_test.go "$module_dir/"
fi
if has_feature '  /call/video:' "$upstream/docs/openapi.yaml"; then
  cp .github/scripts/video_smoke_test.go "$module_dir/"
fi
if has_feature '  /newsletter/create:' "$upstream/docs/openapi.yaml"; then
  cp .github/scripts/channel_smoke_test.go "$module_dir/"
fi
if has_feature '  /labels:' "$upstream/docs/openapi.yaml"; then
  cp .github/scripts/chat_smoke_test.go "$module_dir/"
fi
if has_feature '  /send/interactive-reply:' "$upstream/docs/openapi.yaml"; then
  cp .github/scripts/interactive_smoke_test.go "$module_dir/"
fi
# Earlier server tags predate recurring sends.
if has_feature 'func (r ApiSendAudioRequest) Weekdays(' "$generated/api_send.go"; then
  cp .github/scripts/release_smoke_test.go "$module_dir/"
fi
(
  cd "$module_dir"
  test "$(go list -m)" = "$module_path"
  go mod edit -toolchain="$(go env GOVERSION)"
  go mod tidy
  go test -v ./...
)
rm -f "$module_dir"/{chat,channel,release,voice,video,blast,device,interactive}_smoke_test.go
