# \CallAPI

All URIs are relative to *http://localhost:3000*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AnswerVoiceCall**](CallAPI.md#AnswerVoiceCall) | **Post** /call/answer | Answer a ringing 1:1 voice call (beta)
[**ControlCallMedia**](CallAPI.md#ControlCallMedia) | **Post** /call/media | Play audio or control recording on an opted-in call (beta)
[**DownloadCallRecording**](CallAPI.md#DownloadCallRecording) | **Get** /call/recording | Download the completed recording as stereo WAV (beta)
[**GetVoiceCallStatus**](CallAPI.md#GetVoiceCallStatus) | **Get** /call/status | Inspect the current or last ended voice call (beta)
[**HangupVoiceCall**](CallAPI.md#HangupVoiceCall) | **Post** /call/hangup | End an answered call or cancel an outgoing call (beta)
[**ListCallLogs**](CallAPI.md#ListCallLogs) | **Get** /call/logs | Get list of call logs
[**OpenCallVideo**](CallAPI.md#OpenCallVideo) | **Get** /call/video | Upgrade to a bidirectional video WebSocket (experimental)
[**OpenVoiceCallAudio**](CallAPI.md#OpenVoiceCallAudio) | **Get** /call/audio | Upgrade to a bidirectional voice WebSocket (beta)
[**RejectCall**](CallAPI.md#RejectCall) | **Post** /call/reject | Reject an incoming call
[**StartVoiceCall**](CallAPI.md#StartVoiceCall) | **Post** /call/start | Start a 1:1 voice call (beta)



## AnswerVoiceCall

> VoiceCallResponse AnswerVoiceCall(ctx).AnswerVoiceCallRequest(answerVoiceCallRequest).XDeviceId(xDeviceId).Execute()

Answer a ringing 1:1 voice call (beta)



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
	answerVoiceCallRequest := *openapiclient.NewAnswerVoiceCallRequest("ABC123DEF456") // AnswerVoiceCallRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CallAPI.AnswerVoiceCall(context.Background()).AnswerVoiceCallRequest(answerVoiceCallRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CallAPI.AnswerVoiceCall``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AnswerVoiceCall`: VoiceCallResponse
	fmt.Fprintf(os.Stdout, "Response from `CallAPI.AnswerVoiceCall`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAnswerVoiceCallRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **answerVoiceCallRequest** | [**AnswerVoiceCallRequest**](AnswerVoiceCallRequest.md) |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**VoiceCallResponse**](VoiceCallResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ControlCallMedia

> VoiceCallResponse ControlCallMedia(ctx).XCallToken(xCallToken).CallId(callId).Action(action).XDeviceId(xDeviceId).Audio(audio).Consent(consent).Execute()

Play audio or control recording on an opted-in call (beta)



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
	xCallToken := "xCallToken_example" // string | Private media_token issued to this call's controller
	callId := "callId_example" // string | 
	action := "action_example" // string | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	audio := os.NewFile(1234, "some_file") // *os.File | Required for play. WAV or MP3, up to 8 MiB and 120 seconds. (optional)
	consent := true // bool | Must be true for start_recording after everyone agrees. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CallAPI.ControlCallMedia(context.Background()).XCallToken(xCallToken).CallId(callId).Action(action).XDeviceId(xDeviceId).Audio(audio).Consent(consent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CallAPI.ControlCallMedia``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ControlCallMedia`: VoiceCallResponse
	fmt.Fprintf(os.Stdout, "Response from `CallAPI.ControlCallMedia`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiControlCallMediaRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xCallToken** | **string** | Private media_token issued to this call&#39;s controller | 
 **callId** | **string** |  | 
 **action** | **string** |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **audio** | ***os.File** | Required for play. WAV or MP3, up to 8 MiB and 120 seconds. | 
 **consent** | **bool** | Must be true for start_recording after everyone agrees. | 

### Return type

[**VoiceCallResponse**](VoiceCallResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: multipart/form-data, application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DownloadCallRecording

> *os.File DownloadCallRecording(ctx).XCallToken(xCallToken).CallId(callId).XDeviceId(xDeviceId).Execute()

Download the completed recording as stereo WAV (beta)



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
	xCallToken := "xCallToken_example" // string | Private media_token issued to this call's controller
	callId := "callId_example" // string | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CallAPI.DownloadCallRecording(context.Background()).XCallToken(xCallToken).CallId(callId).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CallAPI.DownloadCallRecording``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DownloadCallRecording`: *os.File
	fmt.Fprintf(os.Stdout, "Response from `CallAPI.DownloadCallRecording`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDownloadCallRecordingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xCallToken** | **string** | Private media_token issued to this call&#39;s controller | 
 **callId** | **string** |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[***os.File**](*os.File.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: audio/wav

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetVoiceCallStatus

> VoiceCallResponse GetVoiceCallStatus(ctx).XDeviceId(xDeviceId).Execute()

Inspect the current or last ended voice call (beta)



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CallAPI.GetVoiceCallStatus(context.Background()).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CallAPI.GetVoiceCallStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetVoiceCallStatus`: VoiceCallResponse
	fmt.Fprintf(os.Stdout, "Response from `CallAPI.GetVoiceCallStatus`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetVoiceCallStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**VoiceCallResponse**](VoiceCallResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HangupVoiceCall

> VoiceCallResponse HangupVoiceCall(ctx).HangupVoiceCallRequest(hangupVoiceCallRequest).XDeviceId(xDeviceId).Execute()

End an answered call or cancel an outgoing call (beta)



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
	hangupVoiceCallRequest := *openapiclient.NewHangupVoiceCallRequest("ABC123DEF456") // HangupVoiceCallRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CallAPI.HangupVoiceCall(context.Background()).HangupVoiceCallRequest(hangupVoiceCallRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CallAPI.HangupVoiceCall``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HangupVoiceCall`: VoiceCallResponse
	fmt.Fprintf(os.Stdout, "Response from `CallAPI.HangupVoiceCall`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHangupVoiceCallRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hangupVoiceCallRequest** | [**HangupVoiceCallRequest**](HangupVoiceCallRequest.md) |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**VoiceCallResponse**](VoiceCallResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListCallLogs

> CallLogListResponse ListCallLogs(ctx).XDeviceId(xDeviceId).Limit(limit).Offset(offset).ChatJid(chatJid).Execute()

Get list of call logs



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
	limit := int32(56) // int32 | Maximum number of matching items to return. (optional) (default to 25)
	offset := int64(789) // int64 | Number of matching items to skip. (optional) (default to 0)
	chatJid := "6289685028129@s.whatsapp.net" // string | Only return calls belonging to this chat JID (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CallAPI.ListCallLogs(context.Background()).XDeviceId(xDeviceId).Limit(limit).Offset(offset).ChatJid(chatJid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CallAPI.ListCallLogs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCallLogs`: CallLogListResponse
	fmt.Fprintf(os.Stdout, "Response from `CallAPI.ListCallLogs`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListCallLogsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **limit** | **int32** | Maximum number of matching items to return. | [default to 25]
 **offset** | **int64** | Number of matching items to skip. | [default to 0]
 **chatJid** | **string** | Only return calls belonging to this chat JID | 

### Return type

[**CallLogListResponse**](CallLogListResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## OpenCallVideo

> OpenCallVideo(ctx).CallId(callId).DeviceId(deviceId).Execute()

Upgrade to a bidirectional video WebSocket (experimental)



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
	callId := "callId_example" // string | 
	deviceId := "deviceId_example" // string | Exact device slot that started or answered this call. With a Device API key, omit this parameter or supply the key's slot ID or a JID resolving to it. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.CallAPI.OpenCallVideo(context.Background()).CallId(callId).DeviceId(deviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CallAPI.OpenCallVideo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiOpenCallVideoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **callId** | **string** |  | 
 **deviceId** | **string** | Exact device slot that started or answered this call. With a Device API key, omit this parameter or supply the key&#39;s slot ID or a JID resolving to it. | 

### Return type

 (empty response body)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: Not defined

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## OpenVoiceCallAudio

> OpenVoiceCallAudio(ctx).CallId(callId).DeviceId(deviceId).Execute()

Upgrade to a bidirectional voice WebSocket (beta)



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
	callId := "callId_example" // string | 
	deviceId := "deviceId_example" // string | Exact device slot that started or answered this call. With a Device API key, omit this parameter or supply the key's slot ID or a JID resolving to it. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.CallAPI.OpenVoiceCallAudio(context.Background()).CallId(callId).DeviceId(deviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CallAPI.OpenVoiceCallAudio``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiOpenVoiceCallAudioRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **callId** | **string** |  | 
 **deviceId** | **string** | Exact device slot that started or answered this call. With a Device API key, omit this parameter or supply the key&#39;s slot ID or a JID resolving to it. | 

### Return type

 (empty response body)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: Not defined

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RejectCall

> GenericResponse RejectCall(ctx).RejectCallRequest(rejectCallRequest).XDeviceId(xDeviceId).Execute()

Reject an incoming call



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
	rejectCallRequest := *openapiclient.NewRejectCallRequest("628987654321@s.whatsapp.net", "ABC123DEF456") // RejectCallRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CallAPI.RejectCall(context.Background()).RejectCallRequest(rejectCallRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CallAPI.RejectCall``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RejectCall`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `CallAPI.RejectCall`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiRejectCallRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **rejectCallRequest** | [**RejectCallRequest**](RejectCallRequest.md) |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**GenericResponse**](GenericResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## StartVoiceCall

> VoiceCallResponse StartVoiceCall(ctx).StartVoiceCallRequest(startVoiceCallRequest).XDeviceId(xDeviceId).Execute()

Start a 1:1 voice call (beta)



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
	startVoiceCallRequest := *openapiclient.NewStartVoiceCallRequest("+15550100101") // StartVoiceCallRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CallAPI.StartVoiceCall(context.Background()).StartVoiceCallRequest(startVoiceCallRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CallAPI.StartVoiceCall``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `StartVoiceCall`: VoiceCallResponse
	fmt.Fprintf(os.Stdout, "Response from `CallAPI.StartVoiceCall`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiStartVoiceCallRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **startVoiceCallRequest** | [**StartVoiceCallRequest**](StartVoiceCallRequest.md) |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**VoiceCallResponse**](VoiceCallResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

