# GOWA Go SDK v9

The official Go client for the GOWA REST API.

[Generated SDK source](./v9/) · [Go API reference](https://pkg.go.dev/github.com/aldinokemal/gowa-sdk-go/v9) · [Version tags](https://github.com/aldinokemal/gowa-sdk-go/tags)

## Install

Pick the SDK tag that matches your GOWA server. For GOWA v9.11.0:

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

See the [generated v9 documentation](./v9/README.md) for authentication,
configuration, and device-scoped calls.

## Releases

The [Release Go SDK](.github/workflows/release.yml) workflow generates and tests
the client from a published GOWA tag and its exact commit. It pushes the
matching Go module tag and updates the versioned directory in `main` when the
release is the latest in its major version. [Source provenance](./v9/GOWA-SOURCE.txt)
records the upstream tag and commit.

To validate a specific release, run **Release Go SDK** with the tag and leave
publishing disabled. To publish or retry a tag, enable publishing on the
default branch.

## Legacy SDK

The original import `github.com/aldinokemal/sdk-go-whatsapp-web-multidevice`
continues to use the root Go module. Existing consumers can keep that import.
See the [legacy SDK documentation](https://github.com/aldinokemal/gowa-sdk-go/blob/1f0495322c883753d5a72017069a6e1368306be1/README.md)
for its API.
