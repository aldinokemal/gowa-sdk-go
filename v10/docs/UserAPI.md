# \UserAPI

All URIs are relative to *http://localhost:3000*

Method | HTTP request | Description
------------- | ------------- | -------------
[**UserAvatar**](UserAPI.md#UserAvatar) | **Get** /user/avatar | User Avatar
[**UserBlock**](UserAPI.md#UserBlock) | **Post** /user/block | Block a user
[**UserBusinessProfile**](UserAPI.md#UserBusinessProfile) | **Get** /user/business-profile | Get Business Profile Information
[**UserChangeAbout**](UserAPI.md#UserChangeAbout) | **Post** /user/about | Update profile About
[**UserChangeAvatar**](UserAPI.md#UserChangeAvatar) | **Post** /user/avatar | User Change Avatar
[**UserChangePrivacy**](UserAPI.md#UserChangePrivacy) | **Post** /user/my/privacy | Change a privacy setting
[**UserChangePushName**](UserAPI.md#UserChangePushName) | **Post** /user/pushname | User Change Push Name
[**UserCheck**](UserAPI.md#UserCheck) | **Get** /user/check | Check if user is on WhatsApp
[**UserInfo**](UserAPI.md#UserInfo) | **Get** /user/info | User Info
[**UserLid**](UserAPI.md#UserLid) | **Get** /user/lid | Look up a contact&#39;s LID and phone number
[**UserMyBlocklist**](UserAPI.md#UserMyBlocklist) | **Get** /user/my/blocklist | Get the account&#39;s block list
[**UserMyContacts**](UserAPI.md#UserMyContacts) | **Get** /user/my/contacts | List contacts
[**UserMyContactsDetailed**](UserAPI.md#UserMyContactsDetailed) | **Get** /user/my/contacts/detailed | Get list of user contacts with every contact name separate
[**UserMyGroups**](UserAPI.md#UserMyGroups) | **Get** /user/my/groups | List joined groups
[**UserMyNewsletter**](UserAPI.md#UserMyNewsletter) | **Get** /user/my/newsletters | List followed newsletters
[**UserMyPrivacy**](UserAPI.md#UserMyPrivacy) | **Get** /user/my/privacy | User My Privacy Setting
[**UserRemoveAvatar**](UserAPI.md#UserRemoveAvatar) | **Delete** /user/avatar | Remove profile photo
[**UserSubscribePresence**](UserAPI.md#UserSubscribePresence) | **Post** /user/presence/subscribe | Subscribe to contact presence
[**UserUnblock**](UserAPI.md#UserUnblock) | **Post** /user/unblock | Unblock a user



## UserAvatar

> UserAvatarResponse UserAvatar(ctx).Phone(phone).XDeviceId(xDeviceId).IsPreview(isPreview).IsCommunity(isCommunity).Execute()

User Avatar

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
	phone := "6289685028129@s.whatsapp.net" // string | Phone number with country code
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	isPreview := true // bool | Whether to fetch a preview of the avatar (optional)
	isCommunity := false // bool | Whether to fetch a community avatar (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UserAPI.UserAvatar(context.Background()).Phone(phone).XDeviceId(xDeviceId).IsPreview(isPreview).IsCommunity(isCommunity).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UserAPI.UserAvatar``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UserAvatar`: UserAvatarResponse
	fmt.Fprintf(os.Stdout, "Response from `UserAPI.UserAvatar`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUserAvatarRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **phone** | **string** | Phone number with country code | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **isPreview** | **bool** | Whether to fetch a preview of the avatar | 
 **isCommunity** | **bool** | Whether to fetch a community avatar | 

### Return type

[**UserAvatarResponse**](UserAvatarResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UserBlock

> BlocklistResponse UserBlock(ctx).BlockRequest(blockRequest).XDeviceId(xDeviceId).Execute()

Block a user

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
	blockRequest := *openapiclient.NewBlockRequest("628912344551@s.whatsapp.net") // BlockRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UserAPI.UserBlock(context.Background()).BlockRequest(blockRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UserAPI.UserBlock``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UserBlock`: BlocklistResponse
	fmt.Fprintf(os.Stdout, "Response from `UserAPI.UserBlock`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUserBlockRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **blockRequest** | [**BlockRequest**](BlockRequest.md) |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**BlocklistResponse**](BlocklistResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UserBusinessProfile

> BusinessProfileResponse UserBusinessProfile(ctx).Phone(phone).XDeviceId(xDeviceId).Execute()

Get Business Profile Information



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
	phone := "6289685028129@s.whatsapp.net" // string | Phone number with country code of the business account
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UserAPI.UserBusinessProfile(context.Background()).Phone(phone).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UserAPI.UserBusinessProfile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UserBusinessProfile`: BusinessProfileResponse
	fmt.Fprintf(os.Stdout, "Response from `UserAPI.UserBusinessProfile`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUserBusinessProfileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **phone** | **string** | Phone number with country code of the business account | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**BusinessProfileResponse**](BusinessProfileResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UserChangeAbout

> GenericResponse UserChangeAbout(ctx).UserChangeAboutRequest(userChangeAboutRequest).XDeviceId(xDeviceId).Execute()

Update profile About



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
	userChangeAboutRequest := *openapiclient.NewUserChangeAboutRequest("Available on weekdays") // UserChangeAboutRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UserAPI.UserChangeAbout(context.Background()).UserChangeAboutRequest(userChangeAboutRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UserAPI.UserChangeAbout``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UserChangeAbout`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `UserAPI.UserChangeAbout`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUserChangeAboutRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **userChangeAboutRequest** | [**UserChangeAboutRequest**](UserChangeAboutRequest.md) |  | 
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


## UserChangeAvatar

> GenericResponse UserChangeAvatar(ctx).Avatar(avatar).XDeviceId(xDeviceId).Execute()

User Change Avatar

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
	avatar := os.NewFile(1234, "some_file") // *os.File | Non-empty image. GOWA crops a centered square and scales it down to at most 640 pixels per side.
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UserAPI.UserChangeAvatar(context.Background()).Avatar(avatar).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UserAPI.UserChangeAvatar``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UserChangeAvatar`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `UserAPI.UserChangeAvatar`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUserChangeAvatarRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **avatar** | ***os.File** | Non-empty image. GOWA crops a centered square and scales it down to at most 640 pixels per side. | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**GenericResponse**](GenericResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UserChangePrivacy

> UserPrivacyResponse UserChangePrivacy(ctx).UserChangePrivacyRequest(userChangePrivacyRequest).XDeviceId(xDeviceId).Execute()

Change a privacy setting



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
	userChangePrivacyRequest := *openapiclient.NewUserChangePrivacyRequest("last_seen", "contacts") // UserChangePrivacyRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UserAPI.UserChangePrivacy(context.Background()).UserChangePrivacyRequest(userChangePrivacyRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UserAPI.UserChangePrivacy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UserChangePrivacy`: UserPrivacyResponse
	fmt.Fprintf(os.Stdout, "Response from `UserAPI.UserChangePrivacy`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUserChangePrivacyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **userChangePrivacyRequest** | [**UserChangePrivacyRequest**](UserChangePrivacyRequest.md) |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**UserPrivacyResponse**](UserPrivacyResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UserChangePushName

> GenericResponse UserChangePushName(ctx).UserChangePushNameRequest(userChangePushNameRequest).XDeviceId(xDeviceId).Execute()

User Change Push Name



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
	userChangePushNameRequest := *openapiclient.NewUserChangePushNameRequest("John Doe") // UserChangePushNameRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UserAPI.UserChangePushName(context.Background()).UserChangePushNameRequest(userChangePushNameRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UserAPI.UserChangePushName``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UserChangePushName`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `UserAPI.UserChangePushName`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUserChangePushNameRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **userChangePushNameRequest** | [**UserChangePushNameRequest**](UserChangePushNameRequest.md) |  | 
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


## UserCheck

> UserCheckResponse UserCheck(ctx).XDeviceId(xDeviceId).Phone(phone).Execute()

Check if user is on WhatsApp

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
	phone := "628912344551" // string | Phone number with country code (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UserAPI.UserCheck(context.Background()).XDeviceId(xDeviceId).Phone(phone).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UserAPI.UserCheck``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UserCheck`: UserCheckResponse
	fmt.Fprintf(os.Stdout, "Response from `UserAPI.UserCheck`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUserCheckRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **phone** | **string** | Phone number with country code | 

### Return type

[**UserCheckResponse**](UserCheckResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UserInfo

> UserInfoResponse UserInfo(ctx).Phone(phone).XDeviceId(xDeviceId).Execute()

User Info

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
	phone := "6289685028129@s.whatsapp.net" // string | International phone number, phone JID or contact LID
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UserAPI.UserInfo(context.Background()).Phone(phone).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UserAPI.UserInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UserInfo`: UserInfoResponse
	fmt.Fprintf(os.Stdout, "Response from `UserAPI.UserInfo`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUserInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **phone** | **string** | International phone number, phone JID or contact LID | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**UserInfoResponse**](UserInfoResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UserLid

> UserLIDResponse UserLid(ctx).Phone(phone).XDeviceId(xDeviceId).Execute()

Look up a contact's LID and phone number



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
	phone := "628912344551" // string | International phone number, phone JID or LID (e.g. 123456789012345@lid). Send a leading plus as %2B.
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UserAPI.UserLid(context.Background()).Phone(phone).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UserAPI.UserLid``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UserLid`: UserLIDResponse
	fmt.Fprintf(os.Stdout, "Response from `UserAPI.UserLid`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUserLidRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **phone** | **string** | International phone number, phone JID or LID (e.g. 123456789012345@lid). Send a leading plus as %2B. | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**UserLIDResponse**](UserLIDResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UserMyBlocklist

> MyBlocklistResponse UserMyBlocklist(ctx).XDeviceId(xDeviceId).Limit(limit).Offset(offset).Execute()

Get the account's block list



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
	limit := int32(56) // int32 | Maximum number of matching items to return. Omit it or send 0 to return every item from `offset` onwards. (optional) (default to 0)
	offset := int64(789) // int64 | Number of matching items to skip. (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UserAPI.UserMyBlocklist(context.Background()).XDeviceId(xDeviceId).Limit(limit).Offset(offset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UserAPI.UserMyBlocklist``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UserMyBlocklist`: MyBlocklistResponse
	fmt.Fprintf(os.Stdout, "Response from `UserAPI.UserMyBlocklist`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUserMyBlocklistRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **limit** | **int32** | Maximum number of matching items to return. Omit it or send 0 to return every item from &#x60;offset&#x60; onwards. | [default to 0]
 **offset** | **int64** | Number of matching items to skip. | [default to 0]

### Return type

[**MyBlocklistResponse**](MyBlocklistResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UserMyContacts

> MyListContactsResponse UserMyContacts(ctx).XDeviceId(xDeviceId).Limit(limit).Offset(offset).Execute()

List contacts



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
	limit := int32(56) // int32 | Maximum number of matching items to return. Omit it or send 0 to return every item from `offset` onwards. (optional) (default to 0)
	offset := int64(789) // int64 | Number of matching items to skip. (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UserAPI.UserMyContacts(context.Background()).XDeviceId(xDeviceId).Limit(limit).Offset(offset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UserAPI.UserMyContacts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UserMyContacts`: MyListContactsResponse
	fmt.Fprintf(os.Stdout, "Response from `UserAPI.UserMyContacts`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUserMyContactsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **limit** | **int32** | Maximum number of matching items to return. Omit it or send 0 to return every item from &#x60;offset&#x60; onwards. | [default to 0]
 **offset** | **int64** | Number of matching items to skip. | [default to 0]

### Return type

[**MyListContactsResponse**](MyListContactsResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UserMyContactsDetailed

> MyListContactsDetailedResponse UserMyContactsDetailed(ctx).XDeviceId(xDeviceId).Limit(limit).Offset(offset).Execute()

Get list of user contacts with every contact name separate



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
	limit := int32(56) // int32 | Maximum number of matching items to return. Omit it or send 0 to return every item from `offset` onwards. (optional) (default to 0)
	offset := int64(789) // int64 | Number of matching items to skip. (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UserAPI.UserMyContactsDetailed(context.Background()).XDeviceId(xDeviceId).Limit(limit).Offset(offset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UserAPI.UserMyContactsDetailed``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UserMyContactsDetailed`: MyListContactsDetailedResponse
	fmt.Fprintf(os.Stdout, "Response from `UserAPI.UserMyContactsDetailed`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUserMyContactsDetailedRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **limit** | **int32** | Maximum number of matching items to return. Omit it or send 0 to return every item from &#x60;offset&#x60; onwards. | [default to 0]
 **offset** | **int64** | Number of matching items to skip. | [default to 0]

### Return type

[**MyListContactsDetailedResponse**](MyListContactsDetailedResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UserMyGroups

> UserGroupResponse UserMyGroups(ctx).XDeviceId(xDeviceId).Search(search).Limit(limit).Offset(offset).Participants(participants).Execute()

List joined groups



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
	search := "search_example" // string | Case-insensitive substring of the group name or JID. (optional)
	limit := int32(56) // int32 | Maximum number of matching items to return. Omit it or send 0 to return every item from `offset` onwards. (optional) (default to 0)
	offset := int64(789) // int64 | Number of matching items to skip. (optional) (default to 0)
	participants := true // bool | Add each group's `participants` (`jid`, `phone_number`, `lid`, `is_admin`, `is_super_admin`). They come from the same WhatsApp query, so this costs no request per group. `display_name` is left out.  (optional) (default to false)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UserAPI.UserMyGroups(context.Background()).XDeviceId(xDeviceId).Search(search).Limit(limit).Offset(offset).Participants(participants).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UserAPI.UserMyGroups``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UserMyGroups`: UserGroupResponse
	fmt.Fprintf(os.Stdout, "Response from `UserAPI.UserMyGroups`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUserMyGroupsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **search** | **string** | Case-insensitive substring of the group name or JID. | 
 **limit** | **int32** | Maximum number of matching items to return. Omit it or send 0 to return every item from &#x60;offset&#x60; onwards. | [default to 0]
 **offset** | **int64** | Number of matching items to skip. | [default to 0]
 **participants** | **bool** | Add each group&#39;s &#x60;participants&#x60; (&#x60;jid&#x60;, &#x60;phone_number&#x60;, &#x60;lid&#x60;, &#x60;is_admin&#x60;, &#x60;is_super_admin&#x60;). They come from the same WhatsApp query, so this costs no request per group. &#x60;display_name&#x60; is left out.  | [default to false]

### Return type

[**UserGroupResponse**](UserGroupResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UserMyNewsletter

> NewsletterResponse UserMyNewsletter(ctx).XDeviceId(xDeviceId).Limit(limit).Offset(offset).Execute()

List followed newsletters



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
	limit := int32(56) // int32 | Maximum number of matching items to return. Omit it or send 0 to return every item from `offset` onwards. (optional) (default to 0)
	offset := int64(789) // int64 | Number of matching items to skip. (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UserAPI.UserMyNewsletter(context.Background()).XDeviceId(xDeviceId).Limit(limit).Offset(offset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UserAPI.UserMyNewsletter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UserMyNewsletter`: NewsletterResponse
	fmt.Fprintf(os.Stdout, "Response from `UserAPI.UserMyNewsletter`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUserMyNewsletterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **limit** | **int32** | Maximum number of matching items to return. Omit it or send 0 to return every item from &#x60;offset&#x60; onwards. | [default to 0]
 **offset** | **int64** | Number of matching items to skip. | [default to 0]

### Return type

[**NewsletterResponse**](NewsletterResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UserMyPrivacy

> UserPrivacyResponse UserMyPrivacy(ctx).XDeviceId(xDeviceId).Execute()

User My Privacy Setting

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
	resp, r, err := apiClient.UserAPI.UserMyPrivacy(context.Background()).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UserAPI.UserMyPrivacy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UserMyPrivacy`: UserPrivacyResponse
	fmt.Fprintf(os.Stdout, "Response from `UserAPI.UserMyPrivacy`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUserMyPrivacyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**UserPrivacyResponse**](UserPrivacyResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UserRemoveAvatar

> GenericResponse UserRemoveAvatar(ctx).XDeviceId(xDeviceId).Execute()

Remove profile photo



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
	resp, r, err := apiClient.UserAPI.UserRemoveAvatar(context.Background()).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UserAPI.UserRemoveAvatar``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UserRemoveAvatar`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `UserAPI.UserRemoveAvatar`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUserRemoveAvatarRequest struct via the builder pattern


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


## UserSubscribePresence

> UserSubscribePresence200Response UserSubscribePresence(ctx).UserSubscribePresenceRequest(userSubscribePresenceRequest).XDeviceId(xDeviceId).Execute()

Subscribe to contact presence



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
	userSubscribePresenceRequest := *openapiclient.NewUserSubscribePresenceRequest("6289685028129") // UserSubscribePresenceRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UserAPI.UserSubscribePresence(context.Background()).UserSubscribePresenceRequest(userSubscribePresenceRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UserAPI.UserSubscribePresence``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UserSubscribePresence`: UserSubscribePresence200Response
	fmt.Fprintf(os.Stdout, "Response from `UserAPI.UserSubscribePresence`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUserSubscribePresenceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **userSubscribePresenceRequest** | [**UserSubscribePresenceRequest**](UserSubscribePresenceRequest.md) |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**UserSubscribePresence200Response**](UserSubscribePresence200Response.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UserUnblock

> BlocklistResponse UserUnblock(ctx).BlockRequest(blockRequest).XDeviceId(xDeviceId).Execute()

Unblock a user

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
	blockRequest := *openapiclient.NewBlockRequest("628912344551@s.whatsapp.net") // BlockRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UserAPI.UserUnblock(context.Background()).BlockRequest(blockRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UserAPI.UserUnblock``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UserUnblock`: BlocklistResponse
	fmt.Fprintf(os.Stdout, "Response from `UserAPI.UserUnblock`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUserUnblockRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **blockRequest** | [**BlockRequest**](BlockRequest.md) |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**BlocklistResponse**](BlocklistResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

