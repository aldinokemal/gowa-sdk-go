# GOWA Go SDK v9

The official Go client for the GOWA REST API.

[Client source](./client.go) · [OpenAPI contract](./api/openapi.yaml) · [Go API reference](https://pkg.go.dev/github.com/aldinokemal/gowa-sdk-go/v9) · [Version tags](https://github.com/aldinokemal/gowa-sdk-go/tags)

## Install

For new SDK releases, pick the tag matching your server's OpenAPI `info.version`.
For the legacy GOWA v9.11.0 package:

```sh
go get github.com/aldinokemal/gowa-sdk-go/v9@v9.11.0
```

## Quick start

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
