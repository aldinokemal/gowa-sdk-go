# GOWA Go SDK

The official Go client for the GOWA REST API. SDK builds and release checks
use Go 1.27.5. The module retains its Go 1.23 minimum for existing consumers.

[v10 client](./v10/client.go) · [v9 client](./client.go) · [OpenAPI contract](./api/openapi.yaml) · [Go API reference](https://pkg.go.dev/github.com/aldinokemal/gowa-sdk-go/v9) · [Version tags](https://github.com/aldinokemal/gowa-sdk-go/tags)

## Install

For GOWA v10.5.0, use `go get github.com/aldinokemal/gowa-sdk-go/v10@v10.5.0`.
For GOWA v10.4.0, use `go get github.com/aldinokemal/gowa-sdk-go/v10@v10.4.0`.

For GOWA v10.3.0, install the Go SDK patch for OpenAPI 10.3.0.

```sh
go get github.com/aldinokemal/gowa-sdk-go/v10@v10.3.1
```

Go SDK v10.3.1 sends the correct MIME type for Blast images and videos.
The original v10.3.0 client sends these files as `application/octet-stream`,
which the server rejects.

For other releases, select the SDK matching your server's OpenAPI `info.version`.
For v10.2 use `go get github.com/aldinokemal/gowa-sdk-go/v10@v10.2.0`.
For the legacy GOWA v9.11.0 package:

```sh
go get github.com/aldinokemal/gowa-sdk-go/v9@v9.11.0
```

## Account and messaging methods in OpenAPI 10.5.0

Use `github.com/aldinokemal/gowa-sdk-go/v10` at v10.5.0 or later. The
[10.4.0 module](https://pkg.go.dev/github.com/aldinokemal/gowa-sdk-go/v10@v10.4.0)
predates these methods. With a configured `client` and `ctx`, send an exact
option name using the original poll ID and the same chat and device.

```go
vote := gowa.NewVoteInPollRequest("120363025246125486@g.us", []string{"Sushi"})
result, _, err := client.MessageAPI.VoteInPoll(ctx, pollID).
    VoteInPollRequest(*vote).XDeviceId("sales").Execute()
```

Use `[]string{}` to withdraw. A nil slice sends null. The response contains
the vote message ID. Read `status.Results.IsBusiness` from
`DeviceAPI.GetDeviceStatus` only when the results and field are present.
A false value can mean missing metadata or no login.

See the [v10 guide](https://docs.gowaoss.dev/advanced/migrate-to-v10) for
profile About, group member permissions, status colors and fonts, custom
link previews and chat deletion. `ChatAPI.DeleteChat` removes the account's
conversation and local chat history.

## CSV Blast with OpenAPI 10.3.0

Clients generated from OpenAPI 10.3.0 expose `client.SendAPI.PreviewBlast(ctx)` and
`client.SendAPI.CreateBlast(ctx)`. Check `blast_sends` in `/app/info` first. For column
discovery, pass only the CSV and device header. Reopen the CSV for each request
because the Go client closes uploaded files. For image or video messages, attach
the same media to preview and creation. Keep the `.mkv` or `.mp4` filename
extension so the client can identify these containers reliably.

After a full preview, match `sender_ref` with `GET /devices/{device_id}`.
The default device list omits this field for compatibility. Pass it to `SenderRef`
on create and reuse the same `IdempotencyKey` only for identical retries on
that device.

## Voice calls in v10.2.0

Import `github.com/aldinokemal/gowa-sdk-go/v10` at v10.2.0 with a compatible server. Check the selected device
with `client.CallAPI.GetVoiceCallStatus(ctx).XDeviceId("desk").Execute()`. The server must have
`WHATSAPP_VOIP_ENABLED=true` for voice control. Send the media token only
with commands for the originating call and device. Real-time audio needs a
WebSocket client. See the [voice guide](https://docs.gowaoss.dev/examples/voice-calls).

## Legacy v9 quick start

```go
package main

import (
    "context"
    "log"

    gowa "github.com/aldinokemal/gowa-sdk-go/v9"
)

func main() {
    config := gowa.NewConfiguration()
    config.Servers[0].URL = "http://localhost:3000"
    client := gowa.NewAPIClient(config)

    devices, _, err := client.DeviceAPI.ListDevices(context.Background()).Execute()
    if err != nil {
        log.Fatal(err)
    }
    log.Printf("%+v", devices)
}
```

See the [Device API documentation](./docs/DeviceAPI.md) for available calls.
When using HTTP Basic authentication, set `gowa.ContextBasicAuth` on the
request context with a `gowa.BasicAuth` value.

## Releases

The [Release Go SDK](.github/workflows/release.yml) workflow reads the tagged
GOWA OpenAPI document and uses its `info.version` for the Go module tag. A
GOWA release with an OpenAPI version already covered by the SDK skips publishing.
The current v9 SDK is synced to the root of the `v9` branch. Other major
versions use their versioned directories. `GOWA-SOURCE.txt` records the original
GOWA tag and commit.

To reproduce the Go-only v10.3.1 patch, run the generator with
`TAG=v10.3.0`, `GOWA_TAG=v10.3.0` and `SDK_VERSION=10.3.1`.
Each changed OpenAPI contract needs an unused version above the latest SDK tag.

The published v10.2.0 module includes the voice API from [GOWA v10.2.0](https://github.com/aldinokemal/go-whatsapp-web-multidevice/commit/dda4ef2c69873e674444544c77573e9e5b25eaf4).
Its source marker, some generated comments and the default User-Agent still say
10.1.0. The branch contains the corrected metadata. The published tag is unchanged.

The legacy tag `v9.11.0` contains OpenAPI `9.7.0`. Pin new OpenAPI-based SDK
versions explicitly while they sort below that tag. An OpenAPI version
that collides with an existing legacy tag must advance to an unused version.

To validate a specific release, run **Release Go SDK** with the tag and leave
publishing disabled. To publish or retry a tag, enable publishing on the
default branch.

## Legacy SDK

The original import `github.com/aldinokemal/sdk-go-whatsapp-web-multidevice`
continues to use the legacy tags and the [legacy `main` branch](https://github.com/aldinokemal/gowa-sdk-go/tree/main).
Existing consumers can keep that import. See the [legacy SDK documentation](https://github.com/aldinokemal/gowa-sdk-go/blob/1f0495322c883753d5a72017069a6e1368306be1/README.md)
for its API.
