# \ChatwootAPI

All URIs are relative to *http://localhost:3000*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ChatwootDeleteDeviceConfig**](ChatwootAPI.md#ChatwootDeleteDeviceConfig) | **Delete** /devices/{device_id}/chatwoot/config | Delete a device&#39;s Chatwoot config
[**ChatwootDeviceWebhook**](ChatwootAPI.md#ChatwootDeviceWebhook) | **Post** /chatwoot/webhook/{device_id} | Per-device Chatwoot webhook endpoint
[**ChatwootGetDeviceConfig**](ChatwootAPI.md#ChatwootGetDeviceConfig) | **Get** /devices/{device_id}/chatwoot/config | Get a device&#39;s Chatwoot config
[**ChatwootListConfigs**](ChatwootAPI.md#ChatwootListConfigs) | **Get** /chatwoot/configs | List per-device Chatwoot configs
[**ChatwootSyncHistory**](ChatwootAPI.md#ChatwootSyncHistory) | **Post** /chatwoot/sync | Sync message history to Chatwoot
[**ChatwootSyncStatus**](ChatwootAPI.md#ChatwootSyncStatus) | **Get** /chatwoot/sync/status | Get Chatwoot sync progress
[**ChatwootUpsertDeviceConfig**](ChatwootAPI.md#ChatwootUpsertDeviceConfig) | **Put** /devices/{device_id}/chatwoot/config | Create or update a device&#39;s Chatwoot config
[**ChatwootWebhook**](ChatwootAPI.md#ChatwootWebhook) | **Post** /chatwoot/webhook | Chatwoot webhook endpoint



## ChatwootDeleteDeviceConfig

> ChatwootDeleteDeviceConfig200Response ChatwootDeleteDeviceConfig(ctx, deviceId).Execute()

Delete a device's Chatwoot config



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
	deviceId := "my-device-id" // string | Device ID (or WhatsApp JID) whose Chatwoot config is addressed

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ChatwootAPI.ChatwootDeleteDeviceConfig(context.Background(), deviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatwootAPI.ChatwootDeleteDeviceConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ChatwootDeleteDeviceConfig`: ChatwootDeleteDeviceConfig200Response
	fmt.Fprintf(os.Stdout, "Response from `ChatwootAPI.ChatwootDeleteDeviceConfig`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Device ID (or WhatsApp JID) whose Chatwoot config is addressed | 

### Other Parameters

Other parameters are passed through a pointer to a apiChatwootDeleteDeviceConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ChatwootDeleteDeviceConfig200Response**](ChatwootDeleteDeviceConfig200Response.md)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ChatwootDeviceWebhook

> ChatwootDeviceWebhook(ctx, deviceId).Body(body).Execute()

Per-device Chatwoot webhook endpoint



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
	deviceId := "deviceId_example" // string | Device ID (or WhatsApp JID) the webhook is bound to
	body := map[string]interface{}{ ... } // map[string]interface{} |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ChatwootAPI.ChatwootDeviceWebhook(context.Background(), deviceId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatwootAPI.ChatwootDeviceWebhook``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Device ID (or WhatsApp JID) the webhook is bound to | 

### Other Parameters

Other parameters are passed through a pointer to a apiChatwootDeviceWebhookRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | **map[string]interface{}** |  | 

### Return type

 (empty response body)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: Not defined

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ChatwootGetDeviceConfig

> ChatwootGetDeviceConfig200Response ChatwootGetDeviceConfig(ctx, deviceId).Execute()

Get a device's Chatwoot config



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
	deviceId := "my-device-id" // string | Device ID (or WhatsApp JID) whose Chatwoot config is addressed

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ChatwootAPI.ChatwootGetDeviceConfig(context.Background(), deviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatwootAPI.ChatwootGetDeviceConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ChatwootGetDeviceConfig`: ChatwootGetDeviceConfig200Response
	fmt.Fprintf(os.Stdout, "Response from `ChatwootAPI.ChatwootGetDeviceConfig`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Device ID (or WhatsApp JID) whose Chatwoot config is addressed | 

### Other Parameters

Other parameters are passed through a pointer to a apiChatwootGetDeviceConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ChatwootGetDeviceConfig200Response**](ChatwootGetDeviceConfig200Response.md)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ChatwootListConfigs

> ChatwootListConfigs200Response ChatwootListConfigs(ctx).Limit(limit).Offset(offset).Execute()

List per-device Chatwoot configs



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
	limit := int32(56) // int32 | Maximum number of matching items to return. Omit it or send 0 to return every item from `offset` onwards. (optional) (default to 0)
	offset := int64(789) // int64 | Number of matching items to skip. (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ChatwootAPI.ChatwootListConfigs(context.Background()).Limit(limit).Offset(offset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatwootAPI.ChatwootListConfigs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ChatwootListConfigs`: ChatwootListConfigs200Response
	fmt.Fprintf(os.Stdout, "Response from `ChatwootAPI.ChatwootListConfigs`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiChatwootListConfigsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** | Maximum number of matching items to return. Omit it or send 0 to return every item from &#x60;offset&#x60; onwards. | [default to 0]
 **offset** | **int64** | Number of matching items to skip. | [default to 0]

### Return type

[**ChatwootListConfigs200Response**](ChatwootListConfigs200Response.md)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ChatwootSyncHistory

> ChatwootSyncResponse ChatwootSyncHistory(ctx).ChatwootSyncHistoryRequest(chatwootSyncHistoryRequest).Execute()

Sync message history to Chatwoot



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
	chatwootSyncHistoryRequest := *openapiclient.NewChatwootSyncHistoryRequest() // ChatwootSyncHistoryRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ChatwootAPI.ChatwootSyncHistory(context.Background()).ChatwootSyncHistoryRequest(chatwootSyncHistoryRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatwootAPI.ChatwootSyncHistory``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ChatwootSyncHistory`: ChatwootSyncResponse
	fmt.Fprintf(os.Stdout, "Response from `ChatwootAPI.ChatwootSyncHistory`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiChatwootSyncHistoryRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **chatwootSyncHistoryRequest** | [**ChatwootSyncHistoryRequest**](ChatwootSyncHistoryRequest.md) |  | 

### Return type

[**ChatwootSyncResponse**](ChatwootSyncResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ChatwootSyncStatus

> ChatwootSyncStatusResponse ChatwootSyncStatus(ctx).DeviceId(deviceId).Execute()

Get Chatwoot sync progress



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
	deviceId := "deviceId_example" // string | Device ID to check sync status for (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ChatwootAPI.ChatwootSyncStatus(context.Background()).DeviceId(deviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatwootAPI.ChatwootSyncStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ChatwootSyncStatus`: ChatwootSyncStatusResponse
	fmt.Fprintf(os.Stdout, "Response from `ChatwootAPI.ChatwootSyncStatus`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiChatwootSyncStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **deviceId** | **string** | Device ID to check sync status for | 

### Return type

[**ChatwootSyncStatusResponse**](ChatwootSyncStatusResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ChatwootUpsertDeviceConfig

> ChatwootUpsertDeviceConfig200Response ChatwootUpsertDeviceConfig(ctx, deviceId).ChatwootUpsertDeviceConfigRequest(chatwootUpsertDeviceConfigRequest).Execute()

Create or update a device's Chatwoot config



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
	deviceId := "my-device-id" // string | Device ID (or WhatsApp JID) whose Chatwoot config is addressed
	chatwootUpsertDeviceConfigRequest := *openapiclient.NewChatwootUpsertDeviceConfigRequest("https://chatwoot.example.com", int32(1), int32(5)) // ChatwootUpsertDeviceConfigRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ChatwootAPI.ChatwootUpsertDeviceConfig(context.Background(), deviceId).ChatwootUpsertDeviceConfigRequest(chatwootUpsertDeviceConfigRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatwootAPI.ChatwootUpsertDeviceConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ChatwootUpsertDeviceConfig`: ChatwootUpsertDeviceConfig200Response
	fmt.Fprintf(os.Stdout, "Response from `ChatwootAPI.ChatwootUpsertDeviceConfig`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Device ID (or WhatsApp JID) whose Chatwoot config is addressed | 

### Other Parameters

Other parameters are passed through a pointer to a apiChatwootUpsertDeviceConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **chatwootUpsertDeviceConfigRequest** | [**ChatwootUpsertDeviceConfigRequest**](ChatwootUpsertDeviceConfigRequest.md) |  | 

### Return type

[**ChatwootUpsertDeviceConfig200Response**](ChatwootUpsertDeviceConfig200Response.md)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ChatwootWebhook

> ChatwootWebhook(ctx).XChatwootSignature(xChatwootSignature).XChatwootTimestamp(xChatwootTimestamp).Secret(secret).Body(body).Execute()

Chatwoot webhook endpoint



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
	xChatwootSignature := "xChatwootSignature_example" // string | Chatwoot signature: sha256=<hex HMAC-SHA256 of \"<timestamp>.<raw body>\" keyed with the webhook secret> (optional)
	xChatwootTimestamp := "xChatwootTimestamp_example" // string | Unix time (seconds) the webhook was signed at (optional)
	secret := "secret_example" // string | The webhook secret. Discouraged; prefer the signature headers. (optional)
	body := map[string]interface{}{ ... } // map[string]interface{} |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ChatwootAPI.ChatwootWebhook(context.Background()).XChatwootSignature(xChatwootSignature).XChatwootTimestamp(xChatwootTimestamp).Secret(secret).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatwootAPI.ChatwootWebhook``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiChatwootWebhookRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xChatwootSignature** | **string** | Chatwoot signature: sha256&#x3D;&lt;hex HMAC-SHA256 of \&quot;&lt;timestamp&gt;.&lt;raw body&gt;\&quot; keyed with the webhook secret&gt; | 
 **xChatwootTimestamp** | **string** | Unix time (seconds) the webhook was signed at | 
 **secret** | **string** | The webhook secret. Discouraged; prefer the signature headers. | 
 **body** | **map[string]interface{}** |  | 

### Return type

 (empty response body)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

