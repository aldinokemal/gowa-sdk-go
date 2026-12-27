# \DeviceAPI

All URIs are relative to *http://localhost:3000*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AddDevice**](DeviceAPI.md#AddDevice) | **Post** /devices | Add a new device
[**CheckDeviceProxy**](DeviceAPI.md#CheckDeviceProxy) | **Post** /devices/{device_id}/proxy/check | Check device proxy
[**DevicePasskeyConfirm**](DeviceAPI.md#DevicePasskeyConfirm) | **Post** /devices/{device_id}/passkey/confirm | Confirm the passkey pairing code
[**DevicePasskeyResponse**](DeviceAPI.md#DevicePasskeyResponse) | **Post** /devices/{device_id}/passkey/response | Submit the WebAuthn assertion for passkey pairing
[**DevicePasskeyStatus**](DeviceAPI.md#DevicePasskeyStatus) | **Get** /devices/{device_id}/passkey | Get pending passkey pairing state
[**GenerateDeviceApiKey**](DeviceAPI.md#GenerateDeviceApiKey) | **Post** /devices/{device_id}/api-key | Generate the first API key for a registered device
[**GetDevice**](DeviceAPI.md#GetDevice) | **Get** /devices/{device_id} | Get device info
[**GetDeviceProxy**](DeviceAPI.md#GetDeviceProxy) | **Get** /devices/{device_id}/proxy | Get device proxy
[**GetDeviceStatus**](DeviceAPI.md#GetDeviceStatus) | **Get** /devices/{device_id}/status | Get device connection status
[**GetDeviceWebhook**](DeviceAPI.md#GetDeviceWebhook) | **Get** /devices/{device_id}/webhook | Get device webhook configuration
[**ListDevices**](DeviceAPI.md#ListDevices) | **Get** /devices | List registered devices
[**LoginDevice**](DeviceAPI.md#LoginDevice) | **Get** /devices/{device_id}/login | Login a device with QR code
[**LoginDeviceWithCode**](DeviceAPI.md#LoginDeviceWithCode) | **Post** /devices/{device_id}/login/code | Login a device with pairing code
[**LogoutDevice**](DeviceAPI.md#LogoutDevice) | **Post** /devices/{device_id}/logout | Logout device
[**OpenDeviceWebSocket**](DeviceAPI.md#OpenDeviceWebSocket) | **Get** /ws | Subscribe to one device&#39;s events over WebSocket
[**ReconnectDevice**](DeviceAPI.md#ReconnectDevice) | **Post** /devices/{device_id}/reconnect | Reconnect device
[**RemoveDevice**](DeviceAPI.md#RemoveDevice) | **Delete** /devices/{device_id} | Remove a device
[**RevokeDeviceApiKey**](DeviceAPI.md#RevokeDeviceApiKey) | **Delete** /devices/{device_id}/api-key | Revoke the device&#39;s API key and restore Basic Auth
[**RotateDeviceApiKey**](DeviceAPI.md#RotateDeviceApiKey) | **Post** /devices/{device_id}/api-key/rotate | Replace an active Device API key
[**SetDeviceProxy**](DeviceAPI.md#SetDeviceProxy) | **Put** /devices/{device_id}/proxy | Set device proxy
[**UpdateDeviceWebhook**](DeviceAPI.md#UpdateDeviceWebhook) | **Patch** /devices/{device_id}/webhook | Set device webhook configuration



## AddDevice

> DeviceAddResponse AddDevice(ctx).AddDeviceRequest(addDeviceRequest).Execute()

Add a new device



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
	addDeviceRequest := *openapiclient.NewAddDeviceRequest() // AddDeviceRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.AddDevice(context.Background()).AddDeviceRequest(addDeviceRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.AddDevice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddDevice`: DeviceAddResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.AddDevice`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAddDeviceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **addDeviceRequest** | [**AddDeviceRequest**](AddDeviceRequest.md) |  | 

### Return type

[**DeviceAddResponse**](DeviceAddResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CheckDeviceProxy

> CheckDeviceProxy200Response CheckDeviceProxy(ctx, deviceId).CheckDeviceProxyRequest(checkDeviceProxyRequest).Execute()

Check device proxy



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
	deviceId := "deviceId_example" // string | Device ID
	checkDeviceProxyRequest := *openapiclient.NewCheckDeviceProxyRequest() // CheckDeviceProxyRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.CheckDeviceProxy(context.Background(), deviceId).CheckDeviceProxyRequest(checkDeviceProxyRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.CheckDeviceProxy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CheckDeviceProxy`: CheckDeviceProxy200Response
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.CheckDeviceProxy`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Device ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCheckDeviceProxyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **checkDeviceProxyRequest** | [**CheckDeviceProxyRequest**](CheckDeviceProxyRequest.md) |  | 

### Return type

[**CheckDeviceProxy200Response**](CheckDeviceProxy200Response.md)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DevicePasskeyConfirm

> GenericResponse DevicePasskeyConfirm(ctx, deviceId).Execute()

Confirm the passkey pairing code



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
	deviceId := "deviceId_example" // string | Device ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.DevicePasskeyConfirm(context.Background(), deviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.DevicePasskeyConfirm``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DevicePasskeyConfirm`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.DevicePasskeyConfirm`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Device ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDevicePasskeyConfirmRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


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


## DevicePasskeyResponse

> GenericResponse DevicePasskeyResponse(ctx, deviceId).WebAuthnAssertion(webAuthnAssertion).Execute()

Submit the WebAuthn assertion for passkey pairing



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
	deviceId := "deviceId_example" // string | Device ID
	webAuthnAssertion := *openapiclient.NewWebAuthnAssertion("XcnXe2W9me1XZTGii6JI9A", "XcnXe2W9me1XZTGii6JI9A", "public-key", *openapiclient.NewWebAuthnAssertionResponse("ClientDataJSON_example", "AuthenticatorData_example", "Signature_example")) // WebAuthnAssertion | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.DevicePasskeyResponse(context.Background(), deviceId).WebAuthnAssertion(webAuthnAssertion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.DevicePasskeyResponse``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DevicePasskeyResponse`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.DevicePasskeyResponse`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Device ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDevicePasskeyResponseRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **webAuthnAssertion** | [**WebAuthnAssertion**](WebAuthnAssertion.md) |  | 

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


## DevicePasskeyStatus

> PasskeyStatusResponse DevicePasskeyStatus(ctx, deviceId).Execute()

Get pending passkey pairing state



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
	deviceId := "deviceId_example" // string | Device ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.DevicePasskeyStatus(context.Background(), deviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.DevicePasskeyStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DevicePasskeyStatus`: PasskeyStatusResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.DevicePasskeyStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Device ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDevicePasskeyStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**PasskeyStatusResponse**](PasskeyStatusResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GenerateDeviceApiKey

> GenerateDeviceApiKey200Response GenerateDeviceApiKey(ctx, deviceId).DeviceApiKeyRequest(deviceApiKeyRequest).Execute()

Generate the first API key for a registered device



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
	deviceId := "sales-1" // string | Exact registered device ID.
	deviceApiKeyRequest := *openapiclient.NewDeviceApiKeyRequest([]string{"Scopes_example"}) // DeviceApiKeyRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GenerateDeviceApiKey(context.Background(), deviceId).DeviceApiKeyRequest(deviceApiKeyRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GenerateDeviceApiKey``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GenerateDeviceApiKey`: GenerateDeviceApiKey200Response
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GenerateDeviceApiKey`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Exact registered device ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGenerateDeviceApiKeyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **deviceApiKeyRequest** | [**DeviceApiKeyRequest**](DeviceApiKeyRequest.md) |  | 

### Return type

[**GenerateDeviceApiKey200Response**](GenerateDeviceApiKey200Response.md)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDevice

> DeviceInfoResponse GetDevice(ctx, deviceId).Execute()

Get device info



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
	deviceId := "deviceId_example" // string | Device ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetDevice(context.Background(), deviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetDevice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDevice`: DeviceInfoResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetDevice`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Device ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDeviceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**DeviceInfoResponse**](DeviceInfoResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDeviceProxy

> GetDeviceProxy200Response GetDeviceProxy(ctx, deviceId).Execute()

Get device proxy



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
	deviceId := "deviceId_example" // string | Device ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetDeviceProxy(context.Background(), deviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetDeviceProxy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDeviceProxy`: GetDeviceProxy200Response
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetDeviceProxy`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Device ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDeviceProxyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**GetDeviceProxy200Response**](GetDeviceProxy200Response.md)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDeviceStatus

> DeviceStatusResponse GetDeviceStatus(ctx, deviceId).Execute()

Get device connection status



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
	deviceId := "deviceId_example" // string | Device ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetDeviceStatus(context.Background(), deviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetDeviceStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDeviceStatus`: DeviceStatusResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetDeviceStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Device ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDeviceStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**DeviceStatusResponse**](DeviceStatusResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDeviceWebhook

> DeviceWebhookResponse GetDeviceWebhook(ctx, deviceId).Execute()

Get device webhook configuration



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
	deviceId := "deviceId_example" // string | Device ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetDeviceWebhook(context.Background(), deviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetDeviceWebhook``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDeviceWebhook`: DeviceWebhookResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetDeviceWebhook`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Device ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDeviceWebhookRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**DeviceWebhookResponse**](DeviceWebhookResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListDevices

> DeviceListResponse ListDevices(ctx).Limit(limit).Offset(offset).IncludeApiKeyScopes(includeApiKeyScopes).Execute()

List registered devices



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
	includeApiKeyScopes := true // bool | Set to true to include `api_key_scopes` for slots with an active key. Other device responses omit this field. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.ListDevices(context.Background()).Limit(limit).Offset(offset).IncludeApiKeyScopes(includeApiKeyScopes).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.ListDevices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListDevices`: DeviceListResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.ListDevices`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListDevicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** | Maximum number of matching items to return. Omit it or send 0 to return every item from &#x60;offset&#x60; onwards. | [default to 0]
 **offset** | **int64** | Number of matching items to skip. | [default to 0]
 **includeApiKeyScopes** | **bool** | Set to true to include &#x60;api_key_scopes&#x60; for slots with an active key. Other device responses omit this field. | 

### Return type

[**DeviceListResponse**](DeviceListResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## LoginDevice

> DeviceLoginResponse LoginDevice(ctx, deviceId).Execute()

Login a device with QR code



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
	deviceId := "deviceId_example" // string | Device ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.LoginDevice(context.Background(), deviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.LoginDevice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `LoginDevice`: DeviceLoginResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.LoginDevice`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Device ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiLoginDeviceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**DeviceLoginResponse**](DeviceLoginResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## LoginDeviceWithCode

> DeviceLoginWithCodeResponse LoginDeviceWithCode(ctx, deviceId).LoginDeviceWithCodeRequest(loginDeviceWithCodeRequest).Execute()

Login a device with pairing code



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
	deviceId := "deviceId_example" // string | Device ID
	loginDeviceWithCodeRequest := *openapiclient.NewLoginDeviceWithCodeRequest("628912344551") // LoginDeviceWithCodeRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.LoginDeviceWithCode(context.Background(), deviceId).LoginDeviceWithCodeRequest(loginDeviceWithCodeRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.LoginDeviceWithCode``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `LoginDeviceWithCode`: DeviceLoginWithCodeResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.LoginDeviceWithCode`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Device ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiLoginDeviceWithCodeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **loginDeviceWithCodeRequest** | [**LoginDeviceWithCodeRequest**](LoginDeviceWithCodeRequest.md) |  | 

### Return type

[**DeviceLoginWithCodeResponse**](DeviceLoginWithCodeResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## LogoutDevice

> GenericResponse LogoutDevice(ctx, deviceId).Execute()

Logout device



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
	deviceId := "deviceId_example" // string | Device ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.LogoutDevice(context.Background(), deviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.LogoutDevice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `LogoutDevice`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.LogoutDevice`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Device ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiLogoutDeviceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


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


## OpenDeviceWebSocket

> OpenDeviceWebSocket(ctx).DeviceId(deviceId).Events(events).Execute()

Subscribe to one device's events over WebSocket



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
	deviceId := "deviceId_example" // string | Exact slot ID for Basic Auth. A Device API key also accepts a JID resolving to its own slot. (optional)
	events := "message,message.ack" // string | Comma-separated webhook event names or * for all permitted WEBHOOK_EVENT frames. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.DeviceAPI.OpenDeviceWebSocket(context.Background()).DeviceId(deviceId).Events(events).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.OpenDeviceWebSocket``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiOpenDeviceWebSocketRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **deviceId** | **string** | Exact slot ID for Basic Auth. A Device API key also accepts a JID resolving to its own slot. | 
 **events** | **string** | Comma-separated webhook event names or * for all permitted WEBHOOK_EVENT frames. | 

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


## ReconnectDevice

> GenericResponse ReconnectDevice(ctx, deviceId).Execute()

Reconnect device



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
	deviceId := "deviceId_example" // string | Device ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.ReconnectDevice(context.Background(), deviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.ReconnectDevice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ReconnectDevice`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.ReconnectDevice`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Device ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiReconnectDeviceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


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


## RemoveDevice

> GenericResponse RemoveDevice(ctx, deviceId).Execute()

Remove a device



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
	deviceId := "deviceId_example" // string | Device ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.RemoveDevice(context.Background(), deviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.RemoveDevice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RemoveDevice`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.RemoveDevice`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Device ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiRemoveDeviceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**GenericResponse**](GenericResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RevokeDeviceApiKey

> RevokeDeviceApiKey200Response RevokeDeviceApiKey(ctx, deviceId).Execute()

Revoke the device's API key and restore Basic Auth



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
	deviceId := "sales-1" // string | Exact registered device ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.RevokeDeviceApiKey(context.Background(), deviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.RevokeDeviceApiKey``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RevokeDeviceApiKey`: RevokeDeviceApiKey200Response
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.RevokeDeviceApiKey`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Exact registered device ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiRevokeDeviceApiKeyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**RevokeDeviceApiKey200Response**](RevokeDeviceApiKey200Response.md)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RotateDeviceApiKey

> GenerateDeviceApiKey200Response RotateDeviceApiKey(ctx, deviceId).DeviceApiKeyRequest(deviceApiKeyRequest).Execute()

Replace an active Device API key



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
	deviceId := "sales-1" // string | Exact registered device ID.
	deviceApiKeyRequest := *openapiclient.NewDeviceApiKeyRequest([]string{"Scopes_example"}) // DeviceApiKeyRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.RotateDeviceApiKey(context.Background(), deviceId).DeviceApiKeyRequest(deviceApiKeyRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.RotateDeviceApiKey``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RotateDeviceApiKey`: GenerateDeviceApiKey200Response
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.RotateDeviceApiKey`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Exact registered device ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiRotateDeviceApiKeyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **deviceApiKeyRequest** | [**DeviceApiKeyRequest**](DeviceApiKeyRequest.md) |  | 

### Return type

[**GenerateDeviceApiKey200Response**](GenerateDeviceApiKey200Response.md)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetDeviceProxy

> SetDeviceProxy200Response SetDeviceProxy(ctx, deviceId).SetDeviceProxyRequest(setDeviceProxyRequest).Execute()

Set device proxy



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
	deviceId := "deviceId_example" // string | Device ID
	setDeviceProxyRequest := *openapiclient.NewSetDeviceProxyRequest("socks5://user:pass@proxy.example.com:1080") // SetDeviceProxyRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.SetDeviceProxy(context.Background(), deviceId).SetDeviceProxyRequest(setDeviceProxyRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.SetDeviceProxy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetDeviceProxy`: SetDeviceProxy200Response
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.SetDeviceProxy`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Device ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiSetDeviceProxyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **setDeviceProxyRequest** | [**SetDeviceProxyRequest**](SetDeviceProxyRequest.md) |  | 

### Return type

[**SetDeviceProxy200Response**](SetDeviceProxy200Response.md)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateDeviceWebhook

> DeviceWebhookResponse UpdateDeviceWebhook(ctx, deviceId).UpdateDeviceWebhookRequest(updateDeviceWebhookRequest).Execute()

Set device webhook configuration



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
	deviceId := "deviceId_example" // string | Device ID
	updateDeviceWebhookRequest := *openapiclient.NewUpdateDeviceWebhookRequest() // UpdateDeviceWebhookRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.UpdateDeviceWebhook(context.Background(), deviceId).UpdateDeviceWebhookRequest(updateDeviceWebhookRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.UpdateDeviceWebhook``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateDeviceWebhook`: DeviceWebhookResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.UpdateDeviceWebhook`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | Device ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateDeviceWebhookRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **updateDeviceWebhookRequest** | [**UpdateDeviceWebhookRequest**](UpdateDeviceWebhookRequest.md) |  | 

### Return type

[**DeviceWebhookResponse**](DeviceWebhookResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

