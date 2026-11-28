# \CallAPI

All URIs are relative to *http://localhost:3000*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ListCallLogs**](CallAPI.md#ListCallLogs) | **Get** /call/logs | Get list of call logs
[**RejectCall**](CallAPI.md#RejectCall) | **Post** /call/reject | Reject an incoming call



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
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v9"
)

func main() {
	xDeviceId := "my-device-id" // string | Device identifier for multi-device support. Required when multiple devices are registered. If only one device is registered, it will be used as the default. Can also be provided as `device_id` query parameter.  (optional)
	limit := int32(56) // int32 | Maximum number of call logs to return (optional) (default to 25)
	offset := int32(56) // int32 | Number of call logs to skip (for pagination) (optional) (default to 0)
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
 **xDeviceId** | **string** | Device identifier for multi-device support. Required when multiple devices are registered. If only one device is registered, it will be used as the default. Can also be provided as &#x60;device_id&#x60; query parameter.  | 
 **limit** | **int32** | Maximum number of call logs to return | [default to 25]
 **offset** | **int32** | Number of call logs to skip (for pagination) | [default to 0]
 **chatJid** | **string** | Only return calls belonging to this chat JID | 

### Return type

[**CallLogListResponse**](CallLogListResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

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
	openapiclient "github.com/aldinokemal/gowa-sdk-go/v9"
)

func main() {
	rejectCallRequest := *openapiclient.NewRejectCallRequest("628987654321@s.whatsapp.net", "ABC123DEF456") // RejectCallRequest | 
	xDeviceId := "my-device-id" // string | Device identifier for multi-device support. Required when multiple devices are registered. If only one device is registered, it will be used as the default. Can also be provided as `device_id` query parameter.  (optional)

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
 **xDeviceId** | **string** | Device identifier for multi-device support. Required when multiple devices are registered. If only one device is registered, it will be used as the default. Can also be provided as &#x60;device_id&#x60; query parameter.  | 

### Return type

[**GenericResponse**](GenericResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

