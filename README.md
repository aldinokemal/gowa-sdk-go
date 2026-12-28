# GOWA Go SDK

The official Go client for the GOWA REST API. SDK builds and release checks
use Go 1.27.5. The module retains its Go 1.23 minimum for existing consumers.

[v10 client](./v10/client.go) · [v9 client](./client.go) · [OpenAPI contract](./v10/api/openapi.yaml) · [Go API reference](https://pkg.go.dev/github.com/aldinokemal/gowa-sdk-go/v10) · [Version tags](https://github.com/aldinokemal/gowa-sdk-go/tags)

## Install

For GOWA v10.11.0, install the matching module once it is published.

```sh
go get github.com/aldinokemal/gowa-sdk-go/v10@v10.11.0
```

For v10.4.0 to v10.10.0, replace the version with your server's OpenAPI `info.version`.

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

## Interactive replies and Chatwoot signatures in v10.11.0

Use the message ID, row ID and title from a list stored in the same chat on
the selected device. Device API keys need both `whatsapp:read` and `whatsapp:send`.

```go
reply := gowa.NewSendInteractiveReplyRequest(phone, messageID, "list", rowTitle)
reply.SetSelectedId(rowID)
result, _, err := client.SendAPI.SendInteractiveReply(ctx).
    XDeviceId("desk").IdempotencyKey(key).SendInteractiveReplyRequest(*reply).Execute()
```

This experimental operation sends immediately. Success confirms submission
to WhatsApp. The bot may ignore the reply. Reuse the key only for the same
selection. On HTTP 503 with `RECIPIENT_LOOKUP_FAILED`, retry with backoff.

For `native_flow`, use `SetName` for the button name and `SetParamsJson`
for the JSON object encoded as a string. The final object must fit in
8192 UTF-8 bytes, including any ID that GOWA adds.

On a `ChatwootUpsertDeviceConfigRequest`, call `SetSignMsg(true)` and
`SetSignDelimiter(": ")` to prefix replies with the agent's name.
Use `SetSignMsg(false)` to disable signatures. Omit either field to keep its
current value. Use `SetSignMsgNil()` or `SetSignDelimiterNil()`
to restore the corresponding server default.

## Device API keys in v10.10.0

Use separate contexts for administrator and device requests. Set
`gowa.ContextBasicAuth` for key management and `gowa.ContextAccessToken`
to the raw device key for WhatsApp operations. The key selects its device.

```go
admin := context.WithValue(ctx, gowa.ContextBasicAuth, gowa.BasicAuth{UserName: user, Password: password})
devices, _, err := client.DeviceAPI.ListDevices(admin).IncludeApiKeyScopes(true).Execute()
if err != nil {
    return err
}

deviceCtx := context.WithValue(ctx, gowa.ContextAccessToken, deviceKey)
contact, _, err := client.UserAPI.UserLid(deviceCtx).Phone("12025550101").Execute()
```

`client.DeviceAPI.RotateDeviceApiKey(admin, "desk").Execute()` keeps the current scopes.
To replace them, pass a complete list with `.DeviceApiKeyRequest(*gowa.NewDeviceApiKeyRequest(scopes))`
before `.Execute()`. Store the returned key securely. Rotation invalidates the old key immediately.

`DeviceInfo` now contains a slice of scopes, so use `device.GetId()` for
comparisons and map keys.

Use administrator Basic Auth for `GET /app/info`. Device keys cannot access
this route. Check `results.video_note` before using `.AsNote(true)` on `SendVideo`.

## Group invitations and error codes in v10.9.0

Call `SetSendInvite(true)` on the `ManageParticipantRequest` for `AddParticipantToGroup`
to message an invitation to people WhatsApp refuses to add. Set a retry key
with `.IdempotencyKey("key")` and read `AddRequest` on each result for the outcome.

On HTTP 400, check for `VALIDATION_ERROR` instead of `BAD_REQUEST`,
`INVALID_REQUEST` and `INVALID_GROUP_ID`.

## Chat labels and notifications in v10.7.0

Check `results.labels` and `results.chat_mute` in `GET /app/info` before using
these features. To list chats with label `"7"` and read all their label IDs,
use the same device that supplied the ID through `ListLabels`.

```go
chats, _, err := client.ChatAPI.ListChats(ctx).
    XDeviceId("sales").LabelId("7").IncludeLabels(true).Execute()
```

`LabelId` filters chats independently of `IncludeLabels`. Both `ListChats`
and `GetChatMessages` omit label IDs by default for older clients. Pass
`.IncludeLabels(true)` to read them on labeled chats. The new `Chat.Labels`
slice makes `Chat` values unsuitable for `==` or map keys. Use `chat.GetJid()`
within a device, or pair it with the device ID across accounts.

For a rename, set only the name on `NewUpdateLabelRequest()`. Calling
`SetColor(0)` selects the first color. To restore notifications, pass
`*gowa.NewMuteChatRequest(false)` to the `MuteChat` request builder.

## Channels and profile photos in v10.6.0

Check `results.newsletter_management` and `results.remove_avatar` in `GET /app/info`
before using these actions. Create a channel on a selected account and pass
the returned channel JID to mute its notifications.

```go
channel := gowa.NewCreateNewsletterRequest("Store Updates")
channel.SetDescription("News and offers")
created, _, err := client.NewsletterAPI.CreateNewsletter(ctx).
    XDeviceId("sales").CreateNewsletterRequest(*channel).Execute()
if err != nil {
    return err
}
id := created.Results.GetId()
if id == "" {
    return errors.New("missing channel ID")
}
target := gowa.NewFollowNewsletterRequest(id)
_, _, err = client.NewsletterAPI.MuteNewsletter(ctx).
    XDeviceId("sales").FollowNewsletterRequest(*target).Execute()
return err
```

Use `UnmuteNewsletter` with the same request to restore notifications.
`client.UserAPI.UserRemoveAvatar(ctx).XDeviceId("sales").Execute()` deletes
the selected account's own profile photo and takes no body.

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

## Chatwoot configuration in v10.6.0

The device inbox ID is now optional in the REST request. Update Go code that
passed a third argument to the constructor. For an existing inbox, use
`cfg := gowa.NewChatwootUpsertDeviceConfigRequest(chatwootURL, accountID)`
and then `cfg.SetInboxId(inboxID)`. For automatic setup, omit the inbox ID
and call `cfg.SetAutoCreate(true)`. See the [Chatwoot guide](https://docs.gowaoss.dev/integrations/chatwoot#one-inbox-per-device).

## Experimental video calls

Before enabling video, upgrade status pollers to the Go SDK for OpenAPI 10.6.0. The v10.5.0 Go SDK rejects the
new fields on `GET /call/status` even when the last video call has ended.
Voice-only responses keep their original shape.
Check `results.video_calls` in `GET /app/info` first. Before answering, check
`results.video` and `results.call_id` in `GET /call/status` on the same device.
Leave the test tone off.

For a ringing video offer, use `NewAnswerVoiceCallRequest(callID)`, then
`SetBrowserAudio(true)` and `SetVideo(true)`. For outgoing video, set the same
options on `NewStartVoiceCallRequest(target)`. Send the request through
`client.CallAPI.AnswerVoiceCall` or `client.CallAPI.StartVoiceCall`.

The SDK handles REST control. Use a separate WebSocket client for
`/call/audio` and `/call/video`. Attach both within 15 seconds using the same
device and call ID. Send each single-use token (`audio_token` or `video_token`)
as its socket's first text message within 5 seconds of opening. Keep the
tokens out of URLs and logs. The optional `received_video_frames` counter
tracks incoming H.264 frames at the server.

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
