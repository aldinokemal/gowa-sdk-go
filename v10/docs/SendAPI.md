# \SendAPI

All URIs are relative to *http://localhost:3000*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CancelBlast**](SendAPI.md#CancelBlast) | **Post** /send/blasts/{id}/cancel | Cancel a Blast
[**CancelScheduledSend**](SendAPI.md#CancelScheduledSend) | **Post** /send/schedules/{schedule_id}/cancel | Cancel a scheduled send
[**CreateBlast**](SendAPI.md#CreateBlast) | **Post** /send/blasts | Create a Blast
[**GetBlast**](SendAPI.md#GetBlast) | **Get** /send/blasts/{id} | Get a Blast
[**GetScheduledSend**](SendAPI.md#GetScheduledSend) | **Get** /send/schedules/{schedule_id} | Get a scheduled send
[**ListBlastRecipients**](SendAPI.md#ListBlastRecipients) | **Get** /send/blasts/{id}/recipients | List Blast recipients
[**ListBlasts**](SendAPI.md#ListBlasts) | **Get** /send/blasts | List Blasts
[**ListScheduledSends**](SendAPI.md#ListScheduledSends) | **Get** /send/schedules | List scheduled sends
[**PauseBlast**](SendAPI.md#PauseBlast) | **Post** /send/blasts/{id}/pause | Pause a Blast
[**PauseScheduledSend**](SendAPI.md#PauseScheduledSend) | **Post** /send/schedules/{schedule_id}/pause | Pause a scheduled send
[**PreviewBlast**](SendAPI.md#PreviewBlast) | **Post** /send/blasts/preview | Preview a Blast
[**ResumeBlast**](SendAPI.md#ResumeBlast) | **Post** /send/blasts/{id}/resume | Resume a Blast
[**ResumeScheduledSend**](SendAPI.md#ResumeScheduledSend) | **Post** /send/schedules/{schedule_id}/resume | Resume a paused scheduled send
[**SendAudio**](SendAPI.md#SendAudio) | **Post** /send/audio | Send Audio
[**SendChatPresence**](SendAPI.md#SendChatPresence) | **Post** /send/chat-presence | Send chat presence (typing indicator)
[**SendContact**](SendAPI.md#SendContact) | **Post** /send/contact | Send Contact
[**SendFile**](SendAPI.md#SendFile) | **Post** /send/file | Send File
[**SendImage**](SendAPI.md#SendImage) | **Post** /send/image | Send Image
[**SendInteractive**](SendAPI.md#SendInteractive) | **Post** /send/interactive | Send an experimental interactive message
[**SendInteractiveReply**](SendAPI.md#SendInteractiveReply) | **Post** /send/interactive-reply | Answer a received list, buttons, template or native-flow message (experimental)
[**SendLink**](SendAPI.md#SendLink) | **Post** /send/link | Send Link
[**SendLocation**](SendAPI.md#SendLocation) | **Post** /send/location | Send Location
[**SendMessage**](SendAPI.md#SendMessage) | **Post** /send/message | Send Message
[**SendPoll**](SendAPI.md#SendPoll) | **Post** /send/poll | Create a poll
[**SendPresence**](SendAPI.md#SendPresence) | **Post** /send/presence | Send presence status
[**SendSticker**](SendAPI.md#SendSticker) | **Post** /send/sticker | Send Sticker
[**SendVideo**](SendAPI.md#SendVideo) | **Post** /send/video | Send Video



## CancelBlast

> BlastSummaryResponse CancelBlast(ctx, id).XDeviceId(xDeviceId).Execute()

Cancel a Blast



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	id := "id_example" // string | ID returned in the Blast summary.
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.CancelBlast(context.Background(), id).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.CancelBlast``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CancelBlast`: BlastSummaryResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.CancelBlast`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | ID returned in the Blast summary. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCancelBlastRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**BlastSummaryResponse**](BlastSummaryResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/plain

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CancelScheduledSend

> GenericResponse CancelScheduledSend(ctx, scheduleId).XDeviceId(xDeviceId).Execute()

Cancel a scheduled send



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	scheduleId := "scheduleId_example" // string | Schedule ID returned as `schedule_id` by a scheduled send
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.CancelScheduledSend(context.Background(), scheduleId).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.CancelScheduledSend``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CancelScheduledSend`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.CancelScheduledSend`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**scheduleId** | **string** | Schedule ID returned as &#x60;schedule_id&#x60; by a scheduled send | 

### Other Parameters

Other parameters are passed through a pointer to a apiCancelScheduledSendRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**GenericResponse**](GenericResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateBlast

> BlastSummaryResponse CreateBlast(ctx).RecipientsCsv(recipientsCsv).Name(name).MessageType(messageType).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).SenderRef(senderRef).Template(template).IntervalSeconds(intervalSeconds).ScheduledAt(scheduledAt).Timezone(timezone).Image(image).Video(video).File(file).Execute()

Create a Blast



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	recipientsCsv := os.NewFile(1234, "some_file") // *os.File | 
	name := "name_example" // string | 
	messageType := "messageType_example" // string | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	idempotencyKey := "sdk-blast-appointments-01" // string | Omit this header or send it once with 1 to 255 printable ASCII characters. Empty or repeated headers return 400 INVALID_IDEMPOTENCY_KEY. Retrying the same request with the same key, account and slot returns the stored Blast even after a restart, cancellation or the scheduled time. Deleting the slot clears this record and invalidates old Blast IDs and sender references even if you reuse the alias. An unpaired slot returns 409 DEVICE_NOT_READY. Reusing the key in that slot with different content or a different paired account returns 409 IDEMPOTENCY_KEY_REUSED.  (optional)
	senderRef := "senderRef_example" // string | Optional sender check. Copy `results.sender_ref` from the full preview unchanged. (optional)
	template := "template_example" // string |  (optional)
	intervalSeconds := int32(56) // int32 |  (optional) (default to 2)
	scheduledAt := time.Now() // time.Time | Future RFC 3339 start time through year 9999 UTC. Omit to queue for sending now. (optional)
	timezone := "timezone_example" // string |  (optional)
	image := os.NewFile(1234, "some_file") // *os.File |  (optional)
	video := os.NewFile(1234, "some_file") // *os.File |  (optional)
	file := os.NewFile(1234, "some_file") // *os.File |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.CreateBlast(context.Background()).RecipientsCsv(recipientsCsv).Name(name).MessageType(messageType).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).SenderRef(senderRef).Template(template).IntervalSeconds(intervalSeconds).ScheduledAt(scheduledAt).Timezone(timezone).Image(image).Video(video).File(file).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.CreateBlast``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateBlast`: BlastSummaryResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.CreateBlast`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateBlastRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **recipientsCsv** | ***os.File** |  | 
 **name** | **string** |  | 
 **messageType** | **string** |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **idempotencyKey** | **string** | Omit this header or send it once with 1 to 255 printable ASCII characters. Empty or repeated headers return 400 INVALID_IDEMPOTENCY_KEY. Retrying the same request with the same key, account and slot returns the stored Blast even after a restart, cancellation or the scheduled time. Deleting the slot clears this record and invalidates old Blast IDs and sender references even if you reuse the alias. An unpaired slot returns 409 DEVICE_NOT_READY. Reusing the key in that slot with different content or a different paired account returns 409 IDEMPOTENCY_KEY_REUSED.  | 
 **senderRef** | **string** | Optional sender check. Copy &#x60;results.sender_ref&#x60; from the full preview unchanged. | 
 **template** | **string** |  | 
 **intervalSeconds** | **int32** |  | [default to 2]
 **scheduledAt** | **time.Time** | Future RFC 3339 start time through year 9999 UTC. Omit to queue for sending now. | 
 **timezone** | **string** |  | 
 **image** | ***os.File** |  | 
 **video** | ***os.File** |  | 
 **file** | ***os.File** |  | 

### Return type

[**BlastSummaryResponse**](BlastSummaryResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json, text/plain

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetBlast

> BlastSummaryResponse GetBlast(ctx, id).XDeviceId(xDeviceId).Execute()

Get a Blast

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	id := "id_example" // string | ID returned in the Blast summary.
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.GetBlast(context.Background(), id).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.GetBlast``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetBlast`: BlastSummaryResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.GetBlast`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | ID returned in the Blast summary. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetBlastRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**BlastSummaryResponse**](BlastSummaryResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/plain

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetScheduledSend

> ScheduleResponse GetScheduledSend(ctx, scheduleId).XDeviceId(xDeviceId).Execute()

Get a scheduled send

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	scheduleId := "scheduleId_example" // string | Schedule ID returned as `schedule_id` by a scheduled send
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.GetScheduledSend(context.Background(), scheduleId).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.GetScheduledSend``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetScheduledSend`: ScheduleResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.GetScheduledSend`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**scheduleId** | **string** | Schedule ID returned as &#x60;schedule_id&#x60; by a scheduled send | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetScheduledSendRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**ScheduleResponse**](ScheduleResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListBlastRecipients

> BlastRecipientListResponse ListBlastRecipients(ctx, id).XDeviceId(xDeviceId).Status(status).Limit(limit).Offset(offset).Execute()

List Blast recipients

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	id := "id_example" // string | ID returned in the Blast summary.
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	status := openapiclient.BlastRecipientStatus("pending") // BlastRecipientStatus | Filter by recipient status. (optional)
	limit := int32(56) // int32 | Maximum number of matching items to return. (optional) (default to 25)
	offset := int64(789) // int64 | Number of matching items to skip. (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.ListBlastRecipients(context.Background(), id).XDeviceId(xDeviceId).Status(status).Limit(limit).Offset(offset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.ListBlastRecipients``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListBlastRecipients`: BlastRecipientListResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.ListBlastRecipients`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | ID returned in the Blast summary. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListBlastRecipientsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **status** | [**BlastRecipientStatus**](BlastRecipientStatus.md) | Filter by recipient status. | 
 **limit** | **int32** | Maximum number of matching items to return. | [default to 25]
 **offset** | **int64** | Number of matching items to skip. | [default to 0]

### Return type

[**BlastRecipientListResponse**](BlastRecipientListResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/plain

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListBlasts

> BlastListResponse ListBlasts(ctx).XDeviceId(xDeviceId).Status(status).Limit(limit).Offset(offset).Execute()

List Blasts



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	status := openapiclient.BlastStatus("queued") // BlastStatus | Filter by Blast status. (optional)
	limit := int32(56) // int32 | Maximum number of matching items to return. (optional) (default to 25)
	offset := int64(789) // int64 | Number of matching items to skip. (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.ListBlasts(context.Background()).XDeviceId(xDeviceId).Status(status).Limit(limit).Offset(offset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.ListBlasts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListBlasts`: BlastListResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.ListBlasts`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListBlastsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **status** | [**BlastStatus**](BlastStatus.md) | Filter by Blast status. | 
 **limit** | **int32** | Maximum number of matching items to return. | [default to 25]
 **offset** | **int64** | Number of matching items to skip. | [default to 0]

### Return type

[**BlastListResponse**](BlastListResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/plain

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListScheduledSends

> ScheduleListResponse ListScheduledSends(ctx).XDeviceId(xDeviceId).Status(status).Search(search).MessageType(messageType).Limit(limit).Offset(offset).Execute()

List scheduled sends



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	status := "status_example" // string | Only schedules in this status (optional)
	search := "search_example" // string | Match the recipient or the message text (optional)
	messageType := "messageType_example" // string | Only this kind of scheduled send (optional)
	limit := int32(56) // int32 | Maximum number of matching items to return. (optional) (default to 25)
	offset := int64(789) // int64 | Number of matching items to skip. (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.ListScheduledSends(context.Background()).XDeviceId(xDeviceId).Status(status).Search(search).MessageType(messageType).Limit(limit).Offset(offset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.ListScheduledSends``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListScheduledSends`: ScheduleListResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.ListScheduledSends`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListScheduledSendsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **status** | **string** | Only schedules in this status | 
 **search** | **string** | Match the recipient or the message text | 
 **messageType** | **string** | Only this kind of scheduled send | 
 **limit** | **int32** | Maximum number of matching items to return. | [default to 25]
 **offset** | **int64** | Number of matching items to skip. | [default to 0]

### Return type

[**ScheduleListResponse**](ScheduleListResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PauseBlast

> BlastSummaryResponse PauseBlast(ctx, id).XDeviceId(xDeviceId).Execute()

Pause a Blast



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	id := "id_example" // string | ID returned in the Blast summary.
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.PauseBlast(context.Background(), id).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.PauseBlast``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PauseBlast`: BlastSummaryResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.PauseBlast`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | ID returned in the Blast summary. | 

### Other Parameters

Other parameters are passed through a pointer to a apiPauseBlastRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**BlastSummaryResponse**](BlastSummaryResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/plain

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PauseScheduledSend

> GenericResponse PauseScheduledSend(ctx, scheduleId).XDeviceId(xDeviceId).Execute()

Pause a scheduled send



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	scheduleId := "scheduleId_example" // string | Schedule ID returned as `schedule_id` by a scheduled send
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.PauseScheduledSend(context.Background(), scheduleId).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.PauseScheduledSend``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PauseScheduledSend`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.PauseScheduledSend`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**scheduleId** | **string** | Schedule ID returned as &#x60;schedule_id&#x60; by a scheduled send | 

### Other Parameters

Other parameters are passed through a pointer to a apiPauseScheduledSendRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**GenericResponse**](GenericResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PreviewBlast

> BlastPreviewResponse PreviewBlast(ctx).RecipientsCsv(recipientsCsv).XDeviceId(xDeviceId).Name(name).MessageType(messageType).Template(template).IntervalSeconds(intervalSeconds).ScheduledAt(scheduledAt).Timezone(timezone).Image(image).Video(video).File(file).Execute()

Preview a Blast



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	recipientsCsv := os.NewFile(1234, "some_file") // *os.File | Comma-delimited UTF-8 CSV, up to 10 MiB. A UTF-8 BOM and quoted multiline fields are accepted. A `phone` header is required. Use international private numbers with 4 to 15 digits, a nonzero first digit and an optional leading plus. Duplicate digit strings are invalid. Limits are 100,000 recipient rows, 256 columns, and 256 KiB per record. 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	name := "name_example" // string | Blast name. Required for a full preview and for creation. (optional)
	messageType := "messageType_example" // string | Required for a full preview and for creation. (optional)
	template := "template_example" // string | Required for text, optional caption for media. Refer to CSV headers using `{{name}}` or `{{phone}}`. Substitution runs once for each recipient. The template and each rendered message are limited to 64 KiB. The total rendered content is limited to 32 MiB.  (optional)
	intervalSeconds := int32(56) // int32 | Minimum seconds before the next attempt (default 2), measured from the end of the previous attempt, including failures. That attempt's interval applies even if the next Blast uses a different interval. The sending account shares this timing across Blasts and sibling slots.  (optional)
	scheduledAt := time.Now() // time.Time | Future RFC 3339 start time through year 9999 UTC. Omit to queue for sending now. (optional)
	timezone := "timezone_example" // string | IANA timezone required when scheduling a Blast. (optional)
	image := os.NewFile(1234, "some_file") // *os.File | One shared upload, required for image Blasts. (optional)
	video := os.NewFile(1234, "some_file") // *os.File | One shared upload, required for video Blasts. (optional)
	file := os.NewFile(1234, "some_file") // *os.File | One shared upload, required for file Blasts. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.PreviewBlast(context.Background()).RecipientsCsv(recipientsCsv).XDeviceId(xDeviceId).Name(name).MessageType(messageType).Template(template).IntervalSeconds(intervalSeconds).ScheduledAt(scheduledAt).Timezone(timezone).Image(image).Video(video).File(file).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.PreviewBlast``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PreviewBlast`: BlastPreviewResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.PreviewBlast`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPreviewBlastRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **recipientsCsv** | ***os.File** | Comma-delimited UTF-8 CSV, up to 10 MiB. A UTF-8 BOM and quoted multiline fields are accepted. A &#x60;phone&#x60; header is required. Use international private numbers with 4 to 15 digits, a nonzero first digit and an optional leading plus. Duplicate digit strings are invalid. Limits are 100,000 recipient rows, 256 columns, and 256 KiB per record.  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **name** | **string** | Blast name. Required for a full preview and for creation. | 
 **messageType** | **string** | Required for a full preview and for creation. | 
 **template** | **string** | Required for text, optional caption for media. Refer to CSV headers using &#x60;{{name}}&#x60; or &#x60;{{phone}}&#x60;. Substitution runs once for each recipient. The template and each rendered message are limited to 64 KiB. The total rendered content is limited to 32 MiB.  | 
 **intervalSeconds** | **int32** | Minimum seconds before the next attempt (default 2), measured from the end of the previous attempt, including failures. That attempt&#39;s interval applies even if the next Blast uses a different interval. The sending account shares this timing across Blasts and sibling slots.  | 
 **scheduledAt** | **time.Time** | Future RFC 3339 start time through year 9999 UTC. Omit to queue for sending now. | 
 **timezone** | **string** | IANA timezone required when scheduling a Blast. | 
 **image** | ***os.File** | One shared upload, required for image Blasts. | 
 **video** | ***os.File** | One shared upload, required for video Blasts. | 
 **file** | ***os.File** | One shared upload, required for file Blasts. | 

### Return type

[**BlastPreviewResponse**](BlastPreviewResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json, text/plain

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ResumeBlast

> BlastSummaryResponse ResumeBlast(ctx, id).XDeviceId(xDeviceId).Execute()

Resume a Blast



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	id := "id_example" // string | ID returned in the Blast summary.
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.ResumeBlast(context.Background(), id).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.ResumeBlast``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ResumeBlast`: BlastSummaryResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.ResumeBlast`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | ID returned in the Blast summary. | 

### Other Parameters

Other parameters are passed through a pointer to a apiResumeBlastRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**BlastSummaryResponse**](BlastSummaryResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/plain

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ResumeScheduledSend

> GenericResponse ResumeScheduledSend(ctx, scheduleId).XDeviceId(xDeviceId).Execute()

Resume a paused scheduled send



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	scheduleId := "scheduleId_example" // string | Schedule ID returned as `schedule_id` by a scheduled send
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.ResumeScheduledSend(context.Background(), scheduleId).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.ResumeScheduledSend``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ResumeScheduledSend`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.ResumeScheduledSend`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**scheduleId** | **string** | Schedule ID returned as &#x60;schedule_id&#x60; by a scheduled send | 

### Other Parameters

Other parameters are passed through a pointer to a apiResumeScheduledSendRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**GenericResponse**](GenericResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SendAudio

> SendResponse SendAudio(ctx).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).ScheduledAt(scheduledAt).Timezone(timezone).Recurrence(recurrence).Weekdays(weekdays).DayOfMonth(dayOfMonth).EndAt(endAt).OccurrenceLimit(occurrenceLimit).Phone(phone).Audio(audio).AudioUrl(audioUrl).Ptt(ptt).ReplyMessageId(replyMessageId).IsForwarded(isForwarded).Duration(duration).Execute()

Send Audio

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	idempotencyKey := "order-1042-confirmation" // string | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send's `message_id` without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original `schedule_id` and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  (optional)
	scheduledAt := time.Now() // time.Time | RFC3339 time of the first send. Must be in the future. The first send always happens at this time, even if it falls outside `weekdays` or `day_of_month`; those set the repeats that follow. (optional)
	timezone := "timezone_example" // string | IANA timezone used to compute recurring runs. Required when scheduled_at is set. (optional)
	recurrence := "recurrence_example" // string | How often to repeat the send (optional) (default to "once")
	weekdays := []int32{int32(123)} // []int32 | Days to send on, 0=Sunday through 6=Saturday. Required when recurrence is weekly. (optional)
	dayOfMonth := int32(56) // int32 | Day of the month to send on, clamped to the month's last day. Required when recurrence is monthly. (optional)
	endAt := time.Now() // time.Time | Recurring only. No sends happen after this time; must be after scheduled_at. (optional)
	occurrenceLimit := int32(56) // int32 | Recurring only. Stop after this many sends. (optional)
	phone := "phone_example" // string | Phone number with country code (optional)
	audio := os.NewFile(1234, "some_file") // *os.File | Audio to send (optional)
	audioUrl := "audioUrl_example" // string | Supply exactly one of `audio` or `audio_url`. The URL must use HTTP or HTTPS. Both sources use the `max_file_size` limit from `/app/info`. (optional)
	ptt := true // bool | Send as a WhatsApp voice note. When true, ffmpeg is required to transcode to OGG Opus. (optional)
	replyMessageId := "replyMessageId_example" // string | Message ID that you want reply (optional)
	isForwarded := true // bool | Whether this is a forwarded message (optional)
	duration := int32(56) // int32 | Disappearing message duration in seconds. Allowed values: 0 (no expiry), 86400 (24h), 604800 (7d), 7776000 (90d). (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.SendAudio(context.Background()).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).ScheduledAt(scheduledAt).Timezone(timezone).Recurrence(recurrence).Weekdays(weekdays).DayOfMonth(dayOfMonth).EndAt(endAt).OccurrenceLimit(occurrenceLimit).Phone(phone).Audio(audio).AudioUrl(audioUrl).Ptt(ptt).ReplyMessageId(replyMessageId).IsForwarded(isForwarded).Duration(duration).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.SendAudio``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendAudio`: SendResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.SendAudio`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSendAudioRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **idempotencyKey** | **string** | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send&#39;s &#x60;message_id&#x60; without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original &#x60;schedule_id&#x60; and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  | 
 **scheduledAt** | **time.Time** | RFC3339 time of the first send. Must be in the future. The first send always happens at this time, even if it falls outside &#x60;weekdays&#x60; or &#x60;day_of_month&#x60;; those set the repeats that follow. | 
 **timezone** | **string** | IANA timezone used to compute recurring runs. Required when scheduled_at is set. | 
 **recurrence** | **string** | How often to repeat the send | [default to &quot;once&quot;]
 **weekdays** | **[]int32** | Days to send on, 0&#x3D;Sunday through 6&#x3D;Saturday. Required when recurrence is weekly. | 
 **dayOfMonth** | **int32** | Day of the month to send on, clamped to the month&#39;s last day. Required when recurrence is monthly. | 
 **endAt** | **time.Time** | Recurring only. No sends happen after this time; must be after scheduled_at. | 
 **occurrenceLimit** | **int32** | Recurring only. Stop after this many sends. | 
 **phone** | **string** | Phone number with country code | 
 **audio** | ***os.File** | Audio to send | 
 **audioUrl** | **string** | Supply exactly one of &#x60;audio&#x60; or &#x60;audio_url&#x60;. The URL must use HTTP or HTTPS. Both sources use the &#x60;max_file_size&#x60; limit from &#x60;/app/info&#x60;. | 
 **ptt** | **bool** | Send as a WhatsApp voice note. When true, ffmpeg is required to transcode to OGG Opus. | 
 **replyMessageId** | **string** | Message ID that you want reply | 
 **isForwarded** | **bool** | Whether this is a forwarded message | 
 **duration** | **int32** | Disappearing message duration in seconds. Allowed values: 0 (no expiry), 86400 (24h), 604800 (7d), 7776000 (90d). | 

### Return type

[**SendResponse**](SendResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SendChatPresence

> SendResponse SendChatPresence(ctx).SendChatPresenceRequest(sendChatPresenceRequest).XDeviceId(xDeviceId).Execute()

Send chat presence (typing indicator)



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	sendChatPresenceRequest := *openapiclient.NewSendChatPresenceRequest("123456789012345@lid", "start") // SendChatPresenceRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.SendChatPresence(context.Background()).SendChatPresenceRequest(sendChatPresenceRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.SendChatPresence``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendChatPresence`: SendResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.SendChatPresence`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSendChatPresenceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **sendChatPresenceRequest** | [**SendChatPresenceRequest**](SendChatPresenceRequest.md) |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**SendResponse**](SendResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SendContact

> SendResponse SendContact(ctx).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).SendContactRequest(sendContactRequest).Execute()

Send Contact

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	idempotencyKey := "order-1042-confirmation" // string | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send's `message_id` without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original `schedule_id` and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  (optional)
	sendContactRequest := *openapiclient.NewSendContactRequest() // SendContactRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.SendContact(context.Background()).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).SendContactRequest(sendContactRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.SendContact``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendContact`: SendResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.SendContact`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSendContactRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **idempotencyKey** | **string** | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send&#39;s &#x60;message_id&#x60; without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original &#x60;schedule_id&#x60; and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  | 
 **sendContactRequest** | [**SendContactRequest**](SendContactRequest.md) |  | 

### Return type

[**SendResponse**](SendResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SendFile

> SendResponse SendFile(ctx).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).ScheduledAt(scheduledAt).Timezone(timezone).Recurrence(recurrence).Weekdays(weekdays).DayOfMonth(dayOfMonth).EndAt(endAt).OccurrenceLimit(occurrenceLimit).Phone(phone).Caption(caption).Mentions(mentions).ReplyMessageId(replyMessageId).File(file).FileUrl(fileUrl).IsForwarded(isForwarded).Duration(duration).Execute()

Send File

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	idempotencyKey := "order-1042-confirmation" // string | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send's `message_id` without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original `schedule_id` and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  (optional)
	scheduledAt := time.Now() // time.Time | RFC3339 time of the first send. Must be in the future. The first send always happens at this time, even if it falls outside `weekdays` or `day_of_month`; those set the repeats that follow. (optional)
	timezone := "timezone_example" // string | IANA timezone used to compute recurring runs. Required when scheduled_at is set. (optional)
	recurrence := "recurrence_example" // string | How often to repeat the send (optional) (default to "once")
	weekdays := []int32{int32(123)} // []int32 | Days to send on, 0=Sunday through 6=Saturday. Required when recurrence is weekly. (optional)
	dayOfMonth := int32(56) // int32 | Day of the month to send on, clamped to the month's last day. Required when recurrence is monthly. (optional)
	endAt := time.Now() // time.Time | Recurring only. No sends happen after this time; must be after scheduled_at. (optional)
	occurrenceLimit := int32(56) // int32 | Recurring only. Stop after this many sends. (optional)
	phone := "phone_example" // string | Phone number with country code (optional)
	caption := "caption_example" // string | Caption to send (optional)
	mentions := []string{"Inner_example"} // []string | List of phone numbers to mention (ghost mentions - no @ required in caption). `@phone` in the caption is also mentioned. Use special keyword \\\"@everyone\\\" to mention all group participants. Send one `mentions` form field per entry.  (optional)
	replyMessageId := "replyMessageId_example" // string | Message ID that you want reply (optional)
	file := os.NewFile(1234, "some_file") // *os.File | File to send (optional)
	fileUrl := "fileUrl_example" // string | Supply exactly one of `file` or `file_url`. The URL must use HTTP or HTTPS. Both sources use the `max_file_size` limit from `/app/info`. (optional)
	isForwarded := true // bool | Whether this is a forwarded message (optional)
	duration := int32(56) // int32 | Disappearing message duration in seconds. Allowed values: 0 (no expiry), 86400 (24h), 604800 (7d), 7776000 (90d). (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.SendFile(context.Background()).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).ScheduledAt(scheduledAt).Timezone(timezone).Recurrence(recurrence).Weekdays(weekdays).DayOfMonth(dayOfMonth).EndAt(endAt).OccurrenceLimit(occurrenceLimit).Phone(phone).Caption(caption).Mentions(mentions).ReplyMessageId(replyMessageId).File(file).FileUrl(fileUrl).IsForwarded(isForwarded).Duration(duration).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.SendFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendFile`: SendResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.SendFile`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSendFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **idempotencyKey** | **string** | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send&#39;s &#x60;message_id&#x60; without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original &#x60;schedule_id&#x60; and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  | 
 **scheduledAt** | **time.Time** | RFC3339 time of the first send. Must be in the future. The first send always happens at this time, even if it falls outside &#x60;weekdays&#x60; or &#x60;day_of_month&#x60;; those set the repeats that follow. | 
 **timezone** | **string** | IANA timezone used to compute recurring runs. Required when scheduled_at is set. | 
 **recurrence** | **string** | How often to repeat the send | [default to &quot;once&quot;]
 **weekdays** | **[]int32** | Days to send on, 0&#x3D;Sunday through 6&#x3D;Saturday. Required when recurrence is weekly. | 
 **dayOfMonth** | **int32** | Day of the month to send on, clamped to the month&#39;s last day. Required when recurrence is monthly. | 
 **endAt** | **time.Time** | Recurring only. No sends happen after this time; must be after scheduled_at. | 
 **occurrenceLimit** | **int32** | Recurring only. Stop after this many sends. | 
 **phone** | **string** | Phone number with country code | 
 **caption** | **string** | Caption to send | 
 **mentions** | **[]string** | List of phone numbers to mention (ghost mentions - no @ required in caption). &#x60;@phone&#x60; in the caption is also mentioned. Use special keyword \\\&quot;@everyone\\\&quot; to mention all group participants. Send one &#x60;mentions&#x60; form field per entry.  | 
 **replyMessageId** | **string** | Message ID that you want reply | 
 **file** | ***os.File** | File to send | 
 **fileUrl** | **string** | Supply exactly one of &#x60;file&#x60; or &#x60;file_url&#x60;. The URL must use HTTP or HTTPS. Both sources use the &#x60;max_file_size&#x60; limit from &#x60;/app/info&#x60;. | 
 **isForwarded** | **bool** | Whether this is a forwarded message | 
 **duration** | **int32** | Disappearing message duration in seconds. Allowed values: 0 (no expiry), 86400 (24h), 604800 (7d), 7776000 (90d). | 

### Return type

[**SendResponse**](SendResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SendImage

> SendResponse SendImage(ctx).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).ScheduledAt(scheduledAt).Timezone(timezone).Recurrence(recurrence).Weekdays(weekdays).DayOfMonth(dayOfMonth).EndAt(endAt).OccurrenceLimit(occurrenceLimit).Phone(phone).Caption(caption).Mentions(mentions).ReplyMessageId(replyMessageId).ViewOnce(viewOnce).Image(image).ImageUrl(imageUrl).Compress(compress).Hd(hd).Duration(duration).IsForwarded(isForwarded).AllowReshare(allowReshare).AsGroupStatus(asGroupStatus).Execute()

Send Image

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	idempotencyKey := "order-1042-confirmation" // string | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send's `message_id` without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original `schedule_id` and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  (optional)
	scheduledAt := time.Now() // time.Time | RFC3339 time of the first send. Must be in the future. The first send always happens at this time, even if it falls outside `weekdays` or `day_of_month`; those set the repeats that follow. (optional)
	timezone := "timezone_example" // string | IANA timezone used to compute recurring runs. Required when scheduled_at is set. (optional)
	recurrence := "recurrence_example" // string | How often to repeat the send (optional) (default to "once")
	weekdays := []int32{int32(123)} // []int32 | Days to send on, 0=Sunday through 6=Saturday. Required when recurrence is weekly. (optional)
	dayOfMonth := int32(56) // int32 | Day of the month to send on, clamped to the month's last day. Required when recurrence is monthly. (optional)
	endAt := time.Now() // time.Time | Recurring only. No sends happen after this time; must be after scheduled_at. (optional)
	occurrenceLimit := int32(56) // int32 | Recurring only. Stop after this many sends. (optional)
	phone := "phone_example" // string | Phone number with country code (optional)
	caption := "caption_example" // string | Caption to send (optional)
	mentions := []string{"Inner_example"} // []string | List of phone numbers to mention (ghost mentions - no @ required in caption). `@phone` in the caption is also mentioned. Use special keyword \\\"@everyone\\\" to mention all group participants. Send one `mentions` form field per entry.  (optional)
	replyMessageId := "replyMessageId_example" // string | Message ID that you want reply (optional)
	viewOnce := true // bool | View once (optional)
	image := os.NewFile(1234, "some_file") // *os.File | Image to send (optional)
	imageUrl := "imageUrl_example" // string | Supply exactly one of `image` or `image_url`. The URL must use HTTP or HTTPS. Both sources use the `max_image_size` limit from `/app/info`. A supported image MIME type is sufficient for URLs without a filename extension. (optional)
	compress := true // bool | Compress image (optional)
	hd := true // bool | Send a high-definition image rendition (maximum edge 2560px). Overrides compress when true. (optional)
	duration := int32(56) // int32 | Disappearing message duration in seconds. Allowed values: 0 (no expiry), 86400 (24h), 604800 (7d), 7776000 (90d). (optional)
	isForwarded := true // bool | Whether this is a forwarded message (optional)
	allowReshare := true // bool | Show the reshare button to status viewers. Requires `phone` to be `status@broadcast` or `as_group_status`; GOWA rejects the field for an ordinary message. (optional)
	asGroupStatus := true // bool | Post as a status of the group in `phone` instead of a chat message. Only members of that group can see it, and it expires after 24 hours. Requires a group JID and cannot be combined with `duration`, `reply_message_id` or `view_once`. In a group where only admins can send messages, the account must be an admin. Otherwise GOWA answers 403 with `GROUP_ADMIN_REQUIRED`. Check `group_status` in `/app/info` first; older servers ignore this field and send an ordinary message to the group. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.SendImage(context.Background()).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).ScheduledAt(scheduledAt).Timezone(timezone).Recurrence(recurrence).Weekdays(weekdays).DayOfMonth(dayOfMonth).EndAt(endAt).OccurrenceLimit(occurrenceLimit).Phone(phone).Caption(caption).Mentions(mentions).ReplyMessageId(replyMessageId).ViewOnce(viewOnce).Image(image).ImageUrl(imageUrl).Compress(compress).Hd(hd).Duration(duration).IsForwarded(isForwarded).AllowReshare(allowReshare).AsGroupStatus(asGroupStatus).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.SendImage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendImage`: SendResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.SendImage`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSendImageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **idempotencyKey** | **string** | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send&#39;s &#x60;message_id&#x60; without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original &#x60;schedule_id&#x60; and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  | 
 **scheduledAt** | **time.Time** | RFC3339 time of the first send. Must be in the future. The first send always happens at this time, even if it falls outside &#x60;weekdays&#x60; or &#x60;day_of_month&#x60;; those set the repeats that follow. | 
 **timezone** | **string** | IANA timezone used to compute recurring runs. Required when scheduled_at is set. | 
 **recurrence** | **string** | How often to repeat the send | [default to &quot;once&quot;]
 **weekdays** | **[]int32** | Days to send on, 0&#x3D;Sunday through 6&#x3D;Saturday. Required when recurrence is weekly. | 
 **dayOfMonth** | **int32** | Day of the month to send on, clamped to the month&#39;s last day. Required when recurrence is monthly. | 
 **endAt** | **time.Time** | Recurring only. No sends happen after this time; must be after scheduled_at. | 
 **occurrenceLimit** | **int32** | Recurring only. Stop after this many sends. | 
 **phone** | **string** | Phone number with country code | 
 **caption** | **string** | Caption to send | 
 **mentions** | **[]string** | List of phone numbers to mention (ghost mentions - no @ required in caption). &#x60;@phone&#x60; in the caption is also mentioned. Use special keyword \\\&quot;@everyone\\\&quot; to mention all group participants. Send one &#x60;mentions&#x60; form field per entry.  | 
 **replyMessageId** | **string** | Message ID that you want reply | 
 **viewOnce** | **bool** | View once | 
 **image** | ***os.File** | Image to send | 
 **imageUrl** | **string** | Supply exactly one of &#x60;image&#x60; or &#x60;image_url&#x60;. The URL must use HTTP or HTTPS. Both sources use the &#x60;max_image_size&#x60; limit from &#x60;/app/info&#x60;. A supported image MIME type is sufficient for URLs without a filename extension. | 
 **compress** | **bool** | Compress image | 
 **hd** | **bool** | Send a high-definition image rendition (maximum edge 2560px). Overrides compress when true. | 
 **duration** | **int32** | Disappearing message duration in seconds. Allowed values: 0 (no expiry), 86400 (24h), 604800 (7d), 7776000 (90d). | 
 **isForwarded** | **bool** | Whether this is a forwarded message | 
 **allowReshare** | **bool** | Show the reshare button to status viewers. Requires &#x60;phone&#x60; to be &#x60;status@broadcast&#x60; or &#x60;as_group_status&#x60;; GOWA rejects the field for an ordinary message. | 
 **asGroupStatus** | **bool** | Post as a status of the group in &#x60;phone&#x60; instead of a chat message. Only members of that group can see it, and it expires after 24 hours. Requires a group JID and cannot be combined with &#x60;duration&#x60;, &#x60;reply_message_id&#x60; or &#x60;view_once&#x60;. In a group where only admins can send messages, the account must be an admin. Otherwise GOWA answers 403 with &#x60;GROUP_ADMIN_REQUIRED&#x60;. Check &#x60;group_status&#x60; in &#x60;/app/info&#x60; first; older servers ignore this field and send an ordinary message to the group. | 

### Return type

[**SendResponse**](SendResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SendInteractive

> SendResponse SendInteractive(ctx).InteractiveSendRequest(interactiveSendRequest).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).Execute()

Send an experimental interactive message



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	interactiveSendRequest := *openapiclient.NewInteractiveSendRequest("Phone_example", "Body_example") // InteractiveSendRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	idempotencyKey := "order-1042-confirmation" // string | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send's `message_id` without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original `schedule_id` and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.SendInteractive(context.Background()).InteractiveSendRequest(interactiveSendRequest).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.SendInteractive``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendInteractive`: SendResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.SendInteractive`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSendInteractiveRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **interactiveSendRequest** | [**InteractiveSendRequest**](InteractiveSendRequest.md) |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **idempotencyKey** | **string** | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send&#39;s &#x60;message_id&#x60; without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original &#x60;schedule_id&#x60; and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  | 

### Return type

[**SendResponse**](SendResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SendInteractiveReply

> SendResponse SendInteractiveReply(ctx).SendInteractiveReplyRequest(sendInteractiveReplyRequest).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).Execute()

Answer a received list, buttons, template or native-flow message (experimental)



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	sendInteractiveReplyRequest := *openapiclient.NewSendInteractiveReplyRequest("6281234567890", "ReplyMessageId_example", "Kind_example", "Title_example") // SendInteractiveReplyRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	idempotencyKey := "order-1042-confirmation" // string | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send's `message_id` without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original `schedule_id` and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.SendInteractiveReply(context.Background()).SendInteractiveReplyRequest(sendInteractiveReplyRequest).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.SendInteractiveReply``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendInteractiveReply`: SendResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.SendInteractiveReply`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSendInteractiveReplyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **sendInteractiveReplyRequest** | [**SendInteractiveReplyRequest**](SendInteractiveReplyRequest.md) |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **idempotencyKey** | **string** | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send&#39;s &#x60;message_id&#x60; without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original &#x60;schedule_id&#x60; and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  | 

### Return type

[**SendResponse**](SendResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SendLink

> SendResponse SendLink(ctx).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).SendLinkRequest(sendLinkRequest).Execute()

Send Link



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	idempotencyKey := "order-1042-confirmation" // string | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send's `message_id` without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original `schedule_id` and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  (optional)
	sendLinkRequest := *openapiclient.NewSendLinkRequest() // SendLinkRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.SendLink(context.Background()).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).SendLinkRequest(sendLinkRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.SendLink``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendLink`: SendResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.SendLink`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSendLinkRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **idempotencyKey** | **string** | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send&#39;s &#x60;message_id&#x60; without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original &#x60;schedule_id&#x60; and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  | 
 **sendLinkRequest** | [**SendLinkRequest**](SendLinkRequest.md) |  | 

### Return type

[**SendResponse**](SendResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SendLocation

> SendResponse SendLocation(ctx).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).SendLocationRequest(sendLocationRequest).Execute()

Send Location

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	idempotencyKey := "order-1042-confirmation" // string | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send's `message_id` without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original `schedule_id` and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  (optional)
	sendLocationRequest := *openapiclient.NewSendLocationRequest() // SendLocationRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.SendLocation(context.Background()).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).SendLocationRequest(sendLocationRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.SendLocation``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendLocation`: SendResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.SendLocation`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSendLocationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **idempotencyKey** | **string** | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send&#39;s &#x60;message_id&#x60; without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original &#x60;schedule_id&#x60; and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  | 
 **sendLocationRequest** | [**SendLocationRequest**](SendLocationRequest.md) |  | 

### Return type

[**SendResponse**](SendResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SendMessage

> SendResponse SendMessage(ctx).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).SendMessageRequest(sendMessageRequest).Execute()

Send Message



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	idempotencyKey := "order-1042-confirmation" // string | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send's `message_id` without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original `schedule_id` and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  (optional)
	sendMessageRequest := *openapiclient.NewSendMessageRequest() // SendMessageRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.SendMessage(context.Background()).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).SendMessageRequest(sendMessageRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.SendMessage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendMessage`: SendResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.SendMessage`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSendMessageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **idempotencyKey** | **string** | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send&#39;s &#x60;message_id&#x60; without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original &#x60;schedule_id&#x60; and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  | 
 **sendMessageRequest** | [**SendMessageRequest**](SendMessageRequest.md) |  | 

### Return type

[**SendResponse**](SendResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SendPoll

> SendResponse SendPoll(ctx).SendPollRequest(sendPollRequest).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).Execute()

Create a poll



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	sendPollRequest := *openapiclient.NewSendPollRequest("6289685024421@s.whatsapp.net", "Siapa Nama Avatar The Last Air Bender?", []string{"Options_example"}, int32(2)) // SendPollRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	idempotencyKey := "order-1042-confirmation" // string | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send's `message_id` without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original `schedule_id` and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.SendPoll(context.Background()).SendPollRequest(sendPollRequest).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.SendPoll``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendPoll`: SendResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.SendPoll`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSendPollRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **sendPollRequest** | [**SendPollRequest**](SendPollRequest.md) |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **idempotencyKey** | **string** | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send&#39;s &#x60;message_id&#x60; without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original &#x60;schedule_id&#x60; and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  | 

### Return type

[**SendResponse**](SendResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SendPresence

> SendResponse SendPresence(ctx).SendPresenceRequest(sendPresenceRequest).XDeviceId(xDeviceId).Execute()

Send presence status

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	sendPresenceRequest := *openapiclient.NewSendPresenceRequest("available") // SendPresenceRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.SendPresence(context.Background()).SendPresenceRequest(sendPresenceRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.SendPresence``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendPresence`: SendResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.SendPresence`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSendPresenceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **sendPresenceRequest** | [**SendPresenceRequest**](SendPresenceRequest.md) |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**SendResponse**](SendResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SendSticker

> SendResponse SendSticker(ctx).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).ScheduledAt(scheduledAt).Timezone(timezone).Recurrence(recurrence).Weekdays(weekdays).DayOfMonth(dayOfMonth).EndAt(endAt).OccurrenceLimit(occurrenceLimit).Phone(phone).Sticker(sticker).StickerUrl(stickerUrl).Duration(duration).ReplyMessageId(replyMessageId).IsForwarded(isForwarded).Execute()

Send Sticker



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	idempotencyKey := "order-1042-confirmation" // string | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send's `message_id` without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original `schedule_id` and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  (optional)
	scheduledAt := time.Now() // time.Time | RFC3339 time of the first send. Must be in the future. The first send always happens at this time, even if it falls outside `weekdays` or `day_of_month`; those set the repeats that follow. (optional)
	timezone := "timezone_example" // string | IANA timezone used to compute recurring runs. Required when scheduled_at is set. (optional)
	recurrence := "recurrence_example" // string | How often to repeat the send (optional) (default to "once")
	weekdays := []int32{int32(123)} // []int32 | Days to send on, 0=Sunday through 6=Saturday. Required when recurrence is weekly. (optional)
	dayOfMonth := int32(56) // int32 | Day of the month to send on, clamped to the month's last day. Required when recurrence is monthly. (optional)
	endAt := time.Now() // time.Time | Recurring only. No sends happen after this time; must be after scheduled_at. (optional)
	occurrenceLimit := int32(56) // int32 | Recurring only. Stop after this many sends. (optional)
	phone := "phone_example" // string | Phone number with country code (optional)
	sticker := os.NewFile(1234, "some_file") // *os.File | Sticker image file (jpg/jpeg/png/webp/gif) (optional)
	stickerUrl := "stickerUrl_example" // string | Supply exactly one of `sticker` or `sticker_url`. The URL must use HTTP or HTTPS. Both sources use the `max_image_size` limit from `/app/info`. A supported image MIME type is sufficient for URLs without a filename extension. (optional)
	duration := int32(56) // int32 | Disappearing message duration in seconds. Allowed values: 0 (no expiry), 86400 (24h), 604800 (7d), 7776000 (90d). (optional)
	replyMessageId := "replyMessageId_example" // string | Message ID that you want reply (optional)
	isForwarded := true // bool | Whether this is a forwarded sticker (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.SendSticker(context.Background()).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).ScheduledAt(scheduledAt).Timezone(timezone).Recurrence(recurrence).Weekdays(weekdays).DayOfMonth(dayOfMonth).EndAt(endAt).OccurrenceLimit(occurrenceLimit).Phone(phone).Sticker(sticker).StickerUrl(stickerUrl).Duration(duration).ReplyMessageId(replyMessageId).IsForwarded(isForwarded).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.SendSticker``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendSticker`: SendResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.SendSticker`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSendStickerRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **idempotencyKey** | **string** | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send&#39;s &#x60;message_id&#x60; without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original &#x60;schedule_id&#x60; and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  | 
 **scheduledAt** | **time.Time** | RFC3339 time of the first send. Must be in the future. The first send always happens at this time, even if it falls outside &#x60;weekdays&#x60; or &#x60;day_of_month&#x60;; those set the repeats that follow. | 
 **timezone** | **string** | IANA timezone used to compute recurring runs. Required when scheduled_at is set. | 
 **recurrence** | **string** | How often to repeat the send | [default to &quot;once&quot;]
 **weekdays** | **[]int32** | Days to send on, 0&#x3D;Sunday through 6&#x3D;Saturday. Required when recurrence is weekly. | 
 **dayOfMonth** | **int32** | Day of the month to send on, clamped to the month&#39;s last day. Required when recurrence is monthly. | 
 **endAt** | **time.Time** | Recurring only. No sends happen after this time; must be after scheduled_at. | 
 **occurrenceLimit** | **int32** | Recurring only. Stop after this many sends. | 
 **phone** | **string** | Phone number with country code | 
 **sticker** | ***os.File** | Sticker image file (jpg/jpeg/png/webp/gif) | 
 **stickerUrl** | **string** | Supply exactly one of &#x60;sticker&#x60; or &#x60;sticker_url&#x60;. The URL must use HTTP or HTTPS. Both sources use the &#x60;max_image_size&#x60; limit from &#x60;/app/info&#x60;. A supported image MIME type is sufficient for URLs without a filename extension. | 
 **duration** | **int32** | Disappearing message duration in seconds. Allowed values: 0 (no expiry), 86400 (24h), 604800 (7d), 7776000 (90d). | 
 **replyMessageId** | **string** | Message ID that you want reply | 
 **isForwarded** | **bool** | Whether this is a forwarded sticker | 

### Return type

[**SendResponse**](SendResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SendVideo

> SendResponse SendVideo(ctx).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).ScheduledAt(scheduledAt).Timezone(timezone).Recurrence(recurrence).Weekdays(weekdays).DayOfMonth(dayOfMonth).EndAt(endAt).OccurrenceLimit(occurrenceLimit).Phone(phone).Caption(caption).Mentions(mentions).ReplyMessageId(replyMessageId).ViewOnce(viewOnce).Video(video).VideoUrl(videoUrl).Compress(compress).Hd(hd).GifPlayback(gifPlayback).Duration(duration).IsForwarded(isForwarded).AllowReshare(allowReshare).AsNote(asNote).AsGroupStatus(asGroupStatus).Execute()

Send Video

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v10"
)

func main() {
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	idempotencyKey := "order-1042-confirmation" // string | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send's `message_id` without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original `schedule_id` and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  (optional)
	scheduledAt := time.Now() // time.Time | RFC3339 time of the first send. Must be in the future. The first send always happens at this time, even if it falls outside `weekdays` or `day_of_month`; those set the repeats that follow. (optional)
	timezone := "timezone_example" // string | IANA timezone used to compute recurring runs. Required when scheduled_at is set. (optional)
	recurrence := "recurrence_example" // string | How often to repeat the send (optional) (default to "once")
	weekdays := []int32{int32(123)} // []int32 | Days to send on, 0=Sunday through 6=Saturday. Required when recurrence is weekly. (optional)
	dayOfMonth := int32(56) // int32 | Day of the month to send on, clamped to the month's last day. Required when recurrence is monthly. (optional)
	endAt := time.Now() // time.Time | Recurring only. No sends happen after this time; must be after scheduled_at. (optional)
	occurrenceLimit := int32(56) // int32 | Recurring only. Stop after this many sends. (optional)
	phone := "phone_example" // string | Phone number with country code (optional)
	caption := "caption_example" // string | Caption to send (optional)
	mentions := []string{"Inner_example"} // []string | List of phone numbers to mention (ghost mentions - no @ required in caption). `@phone` in the caption is also mentioned. Use special keyword \\\"@everyone\\\" to mention all group participants. Send one `mentions` form field per entry.  (optional)
	replyMessageId := "replyMessageId_example" // string | Message ID that you want reply (optional)
	viewOnce := true // bool | View once (optional)
	video := os.NewFile(1234, "some_file") // *os.File | Video to send (optional)
	videoUrl := "videoUrl_example" // string | Supply exactly one of `video` or `video_url`. The URL must use HTTP or HTTPS. Both sources use the `max_video_size` limit from `/app/info`. (optional)
	compress := true // bool | Compress video (optional)
	hd := true // bool | Send an H.264 8-bit YUV 4:2:0 high-definition video rendition at CRF 23, capped at 1280x1280 while preserving aspect ratio and avoiding upscaling. Overrides compress when true. (optional)
	gifPlayback := true // bool | Display video as GIF (looping, silent, autoplay) (optional)
	duration := int32(56) // int32 | Disappearing message duration in seconds. Allowed values: 0 (no expiry), 86400 (24h), 604800 (7d), 7776000 (90d). (optional)
	isForwarded := true // bool | Whether this is a forwarded message (optional)
	allowReshare := true // bool | Show the reshare button to status viewers. Requires `phone` to be `status@broadcast` or `as_group_status`; GOWA rejects the field for an ordinary message. (optional)
	asNote := true // bool | Send as a round video note. Cannot be combined with `caption`, `view_once` or `gif_playback`, or sent to a channel or `status@broadcast`. Check `video_note` in `/app/info` first; older servers ignore this field and send a regular video. (optional)
	asGroupStatus := true // bool | Post as a status of the group in `phone` instead of a chat message. Only members of that group can see it, and it expires after 24 hours. Requires a group JID and cannot be combined with `duration`, `reply_message_id`, `view_once` or `as_note`. In a group where only admins can send messages, the account must be an admin. Otherwise GOWA answers 403 with `GROUP_ADMIN_REQUIRED`. Check `group_status` in `/app/info` first; older servers ignore this field and send an ordinary message to the group. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SendAPI.SendVideo(context.Background()).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).ScheduledAt(scheduledAt).Timezone(timezone).Recurrence(recurrence).Weekdays(weekdays).DayOfMonth(dayOfMonth).EndAt(endAt).OccurrenceLimit(occurrenceLimit).Phone(phone).Caption(caption).Mentions(mentions).ReplyMessageId(replyMessageId).ViewOnce(viewOnce).Video(video).VideoUrl(videoUrl).Compress(compress).Hd(hd).GifPlayback(gifPlayback).Duration(duration).IsForwarded(isForwarded).AllowReshare(allowReshare).AsNote(asNote).AsGroupStatus(asGroupStatus).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SendAPI.SendVideo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendVideo`: SendResponse
	fmt.Fprintf(os.Stdout, "Response from `SendAPI.SendVideo`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSendVideoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **idempotencyKey** | **string** | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send&#39;s &#x60;message_id&#x60; without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original &#x60;schedule_id&#x60; and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  | 
 **scheduledAt** | **time.Time** | RFC3339 time of the first send. Must be in the future. The first send always happens at this time, even if it falls outside &#x60;weekdays&#x60; or &#x60;day_of_month&#x60;; those set the repeats that follow. | 
 **timezone** | **string** | IANA timezone used to compute recurring runs. Required when scheduled_at is set. | 
 **recurrence** | **string** | How often to repeat the send | [default to &quot;once&quot;]
 **weekdays** | **[]int32** | Days to send on, 0&#x3D;Sunday through 6&#x3D;Saturday. Required when recurrence is weekly. | 
 **dayOfMonth** | **int32** | Day of the month to send on, clamped to the month&#39;s last day. Required when recurrence is monthly. | 
 **endAt** | **time.Time** | Recurring only. No sends happen after this time; must be after scheduled_at. | 
 **occurrenceLimit** | **int32** | Recurring only. Stop after this many sends. | 
 **phone** | **string** | Phone number with country code | 
 **caption** | **string** | Caption to send | 
 **mentions** | **[]string** | List of phone numbers to mention (ghost mentions - no @ required in caption). &#x60;@phone&#x60; in the caption is also mentioned. Use special keyword \\\&quot;@everyone\\\&quot; to mention all group participants. Send one &#x60;mentions&#x60; form field per entry.  | 
 **replyMessageId** | **string** | Message ID that you want reply | 
 **viewOnce** | **bool** | View once | 
 **video** | ***os.File** | Video to send | 
 **videoUrl** | **string** | Supply exactly one of &#x60;video&#x60; or &#x60;video_url&#x60;. The URL must use HTTP or HTTPS. Both sources use the &#x60;max_video_size&#x60; limit from &#x60;/app/info&#x60;. | 
 **compress** | **bool** | Compress video | 
 **hd** | **bool** | Send an H.264 8-bit YUV 4:2:0 high-definition video rendition at CRF 23, capped at 1280x1280 while preserving aspect ratio and avoiding upscaling. Overrides compress when true. | 
 **gifPlayback** | **bool** | Display video as GIF (looping, silent, autoplay) | 
 **duration** | **int32** | Disappearing message duration in seconds. Allowed values: 0 (no expiry), 86400 (24h), 604800 (7d), 7776000 (90d). | 
 **isForwarded** | **bool** | Whether this is a forwarded message | 
 **allowReshare** | **bool** | Show the reshare button to status viewers. Requires &#x60;phone&#x60; to be &#x60;status@broadcast&#x60; or &#x60;as_group_status&#x60;; GOWA rejects the field for an ordinary message. | 
 **asNote** | **bool** | Send as a round video note. Cannot be combined with &#x60;caption&#x60;, &#x60;view_once&#x60; or &#x60;gif_playback&#x60;, or sent to a channel or &#x60;status@broadcast&#x60;. Check &#x60;video_note&#x60; in &#x60;/app/info&#x60; first; older servers ignore this field and send a regular video. | 
 **asGroupStatus** | **bool** | Post as a status of the group in &#x60;phone&#x60; instead of a chat message. Only members of that group can see it, and it expires after 24 hours. Requires a group JID and cannot be combined with &#x60;duration&#x60;, &#x60;reply_message_id&#x60;, &#x60;view_once&#x60; or &#x60;as_note&#x60;. In a group where only admins can send messages, the account must be an admin. Otherwise GOWA answers 403 with &#x60;GROUP_ADMIN_REQUIRED&#x60;. Check &#x60;group_status&#x60; in &#x60;/app/info&#x60; first; older servers ignore this field and send an ordinary message to the group. | 

### Return type

[**SendResponse**](SendResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

