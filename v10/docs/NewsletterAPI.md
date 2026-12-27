# \NewsletterAPI

All URIs are relative to *http://localhost:3000*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateNewsletter**](NewsletterAPI.md#CreateNewsletter) | **Post** /newsletter/create | Create newsletter
[**DownloadNewsletterMessageMedia**](NewsletterAPI.md#DownloadNewsletterMessageMedia) | **Get** /newsletter/messages/{server_id}/download | Download media from a newsletter message
[**FollowNewsletter**](NewsletterAPI.md#FollowNewsletter) | **Post** /newsletter/follow | Follow newsletter
[**GetNewsletterInfo**](NewsletterAPI.md#GetNewsletterInfo) | **Get** /newsletter/info | Get newsletter (channel) metadata
[**GetNewsletterMessageUpdates**](NewsletterAPI.md#GetNewsletterMessageUpdates) | **Get** /newsletter/message-updates | Get newsletter message counters
[**GetNewsletterMessages**](NewsletterAPI.md#GetNewsletterMessages) | **Get** /newsletter/messages | Get latest newsletter (channel) messages
[**ListNewsletterLiveUpdates**](NewsletterAPI.md#ListNewsletterLiveUpdates) | **Get** /newsletter/live-updates | List newsletter live-update subscriptions
[**MuteNewsletter**](NewsletterAPI.md#MuteNewsletter) | **Post** /newsletter/mute | Mute newsletter
[**SearchNewsletterDirectory**](NewsletterAPI.md#SearchNewsletterDirectory) | **Get** /newsletter/directory | Browse or search the public channel directory
[**SubscribeNewsletterLiveUpdates**](NewsletterAPI.md#SubscribeNewsletterLiveUpdates) | **Post** /newsletter/live-updates | Subscribe to newsletter live updates
[**UnfollowNewsletter**](NewsletterAPI.md#UnfollowNewsletter) | **Post** /newsletter/unfollow | Unfollow newsletter
[**UnmuteNewsletter**](NewsletterAPI.md#UnmuteNewsletter) | **Post** /newsletter/unmute | Unmute newsletter
[**UnsubscribeNewsletterLiveUpdates**](NewsletterAPI.md#UnsubscribeNewsletterLiveUpdates) | **Delete** /newsletter/live-updates | Stop renewing newsletter live updates



## CreateNewsletter

> NewsletterInfoResponse CreateNewsletter(ctx).CreateNewsletterRequest(createNewsletterRequest).XDeviceId(xDeviceId).Execute()

Create newsletter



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
	createNewsletterRequest := *openapiclient.NewCreateNewsletterRequest("Store Updates") // CreateNewsletterRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NewsletterAPI.CreateNewsletter(context.Background()).CreateNewsletterRequest(createNewsletterRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NewsletterAPI.CreateNewsletter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateNewsletter`: NewsletterInfoResponse
	fmt.Fprintf(os.Stdout, "Response from `NewsletterAPI.CreateNewsletter`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateNewsletterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createNewsletterRequest** | [**CreateNewsletterRequest**](CreateNewsletterRequest.md) |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**NewsletterInfoResponse**](NewsletterInfoResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DownloadNewsletterMessageMedia

> NewsletterMediaDownloadResponse DownloadNewsletterMessageMedia(ctx, serverId).NewsletterId(newsletterId).XDeviceId(xDeviceId).Execute()

Download media from a newsletter message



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
	serverId := int64(8872) // int64 | Newsletter message server ID returned by GET /newsletter/messages
	newsletterId := "120363024512399999@newsletter" // string | Newsletter JID containing the message
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NewsletterAPI.DownloadNewsletterMessageMedia(context.Background(), serverId).NewsletterId(newsletterId).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NewsletterAPI.DownloadNewsletterMessageMedia``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DownloadNewsletterMessageMedia`: NewsletterMediaDownloadResponse
	fmt.Fprintf(os.Stdout, "Response from `NewsletterAPI.DownloadNewsletterMessageMedia`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**serverId** | **int64** | Newsletter message server ID returned by GET /newsletter/messages | 

### Other Parameters

Other parameters are passed through a pointer to a apiDownloadNewsletterMessageMediaRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **newsletterId** | **string** | Newsletter JID containing the message | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**NewsletterMediaDownloadResponse**](NewsletterMediaDownloadResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## FollowNewsletter

> GenericResponse FollowNewsletter(ctx).XDeviceId(xDeviceId).FollowNewsletterRequest(followNewsletterRequest).Execute()

Follow newsletter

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
	followNewsletterRequest := *openapiclient.NewFollowNewsletterRequest("120363024512399999@newsletter") // FollowNewsletterRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NewsletterAPI.FollowNewsletter(context.Background()).XDeviceId(xDeviceId).FollowNewsletterRequest(followNewsletterRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NewsletterAPI.FollowNewsletter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `FollowNewsletter`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `NewsletterAPI.FollowNewsletter`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiFollowNewsletterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **followNewsletterRequest** | [**FollowNewsletterRequest**](FollowNewsletterRequest.md) |  | 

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


## GetNewsletterInfo

> NewsletterInfoResponse GetNewsletterInfo(ctx).XDeviceId(xDeviceId).NewsletterId(newsletterId).Invite(invite).Execute()

Get newsletter (channel) metadata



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
	newsletterId := "120363024512399999@newsletter" // string |  (optional)
	invite := "https://whatsapp.com/channel/0029Va4K0PZ5a245NkngBA2M" // string | Channel invite link (https://whatsapp.com/channel/...) or just the code (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NewsletterAPI.GetNewsletterInfo(context.Background()).XDeviceId(xDeviceId).NewsletterId(newsletterId).Invite(invite).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NewsletterAPI.GetNewsletterInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetNewsletterInfo`: NewsletterInfoResponse
	fmt.Fprintf(os.Stdout, "Response from `NewsletterAPI.GetNewsletterInfo`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetNewsletterInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **newsletterId** | **string** |  | 
 **invite** | **string** | Channel invite link (https://whatsapp.com/channel/...) or just the code | 

### Return type

[**NewsletterInfoResponse**](NewsletterInfoResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetNewsletterMessageUpdates

> NewsletterMessageUpdatesResponse GetNewsletterMessageUpdates(ctx).NewsletterId(newsletterId).After(after).XDeviceId(xDeviceId).Count(count).Since(since).Execute()

Get newsletter message counters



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
	newsletterId := "120363024512399999@newsletter" // string | 
	after := int64(789) // int64 | Exclusive lower bound on message server ID. Start with a known positive server ID.
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	count := int32(56) // int32 |  (optional) (default to 25)
	since := int64(789) // int64 | Unix timestamp in seconds for the update filter. Keep this value fixed during traversal. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NewsletterAPI.GetNewsletterMessageUpdates(context.Background()).NewsletterId(newsletterId).After(after).XDeviceId(xDeviceId).Count(count).Since(since).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NewsletterAPI.GetNewsletterMessageUpdates``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetNewsletterMessageUpdates`: NewsletterMessageUpdatesResponse
	fmt.Fprintf(os.Stdout, "Response from `NewsletterAPI.GetNewsletterMessageUpdates`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetNewsletterMessageUpdatesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **newsletterId** | **string** |  | 
 **after** | **int64** | Exclusive lower bound on message server ID. Start with a known positive server ID. | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **count** | **int32** |  | [default to 25]
 **since** | **int64** | Unix timestamp in seconds for the update filter. Keep this value fixed during traversal. | 

### Return type

[**NewsletterMessageUpdatesResponse**](NewsletterMessageUpdatesResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetNewsletterMessages

> NewsletterMessagesResponse GetNewsletterMessages(ctx).NewsletterId(newsletterId).XDeviceId(xDeviceId).Count(count).Before(before).Execute()

Get latest newsletter (channel) messages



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
	newsletterId := "120363024512399999@newsletter" // string | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	count := int32(56) // int32 | Maximum number of messages in one page. (optional) (default to 25)
	before := int64(789) // int64 | Exclusive upper bound on message server ID. Omit on the first page. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NewsletterAPI.GetNewsletterMessages(context.Background()).NewsletterId(newsletterId).XDeviceId(xDeviceId).Count(count).Before(before).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NewsletterAPI.GetNewsletterMessages``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetNewsletterMessages`: NewsletterMessagesResponse
	fmt.Fprintf(os.Stdout, "Response from `NewsletterAPI.GetNewsletterMessages`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetNewsletterMessagesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **newsletterId** | **string** |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **count** | **int32** | Maximum number of messages in one page. | [default to 25]
 **before** | **int64** | Exclusive upper bound on message server ID. Omit on the first page. | 

### Return type

[**NewsletterMessagesResponse**](NewsletterMessagesResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListNewsletterLiveUpdates

> NewsletterLiveUpdatesListResponse ListNewsletterLiveUpdates(ctx).XDeviceId(xDeviceId).Limit(limit).Offset(offset).Execute()

List newsletter live-update subscriptions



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
	resp, r, err := apiClient.NewsletterAPI.ListNewsletterLiveUpdates(context.Background()).XDeviceId(xDeviceId).Limit(limit).Offset(offset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NewsletterAPI.ListNewsletterLiveUpdates``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListNewsletterLiveUpdates`: NewsletterLiveUpdatesListResponse
	fmt.Fprintf(os.Stdout, "Response from `NewsletterAPI.ListNewsletterLiveUpdates`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListNewsletterLiveUpdatesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **limit** | **int32** | Maximum number of matching items to return. Omit it or send 0 to return every item from &#x60;offset&#x60; onwards. | [default to 0]
 **offset** | **int64** | Number of matching items to skip. | [default to 0]

### Return type

[**NewsletterLiveUpdatesListResponse**](NewsletterLiveUpdatesListResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MuteNewsletter

> GenericResponse MuteNewsletter(ctx).FollowNewsletterRequest(followNewsletterRequest).XDeviceId(xDeviceId).Execute()

Mute newsletter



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
	followNewsletterRequest := *openapiclient.NewFollowNewsletterRequest("120363024512399999@newsletter") // FollowNewsletterRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NewsletterAPI.MuteNewsletter(context.Background()).FollowNewsletterRequest(followNewsletterRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NewsletterAPI.MuteNewsletter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MuteNewsletter`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `NewsletterAPI.MuteNewsletter`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiMuteNewsletterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **followNewsletterRequest** | [**FollowNewsletterRequest**](FollowNewsletterRequest.md) |  | 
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


## SearchNewsletterDirectory

> NewsletterDirectoryResponse SearchNewsletterDirectory(ctx).XDeviceId(xDeviceId).View(view).SearchText(searchText).CountryCodes(countryCodes).Categories(categories).Limit(limit).Cursor(cursor).Execute()

Browse or search the public channel directory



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
	view := "view_example" // string |  (optional) (default to "RECOMMENDED")
	searchText := "news" // string |  (optional)
	countryCodes := []string{"Inner_example"} // []string | ISO 3166-1 alpha-2 codes, repeated or comma separated. Required when browsing a view. (optional)
	categories := []string{"Categories_example"} // []string |  (optional)
	limit := int32(56) // int32 |  (optional) (default to 25)
	cursor := "cursor_example" // string | Opaque next_cursor from the previous page, URL-encoded as a query value. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NewsletterAPI.SearchNewsletterDirectory(context.Background()).XDeviceId(xDeviceId).View(view).SearchText(searchText).CountryCodes(countryCodes).Categories(categories).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NewsletterAPI.SearchNewsletterDirectory``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchNewsletterDirectory`: NewsletterDirectoryResponse
	fmt.Fprintf(os.Stdout, "Response from `NewsletterAPI.SearchNewsletterDirectory`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchNewsletterDirectoryRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **view** | **string** |  | [default to &quot;RECOMMENDED&quot;]
 **searchText** | **string** |  | 
 **countryCodes** | **[]string** | ISO 3166-1 alpha-2 codes, repeated or comma separated. Required when browsing a view. | 
 **categories** | **[]string** |  | 
 **limit** | **int32** |  | [default to 25]
 **cursor** | **string** | Opaque next_cursor from the previous page, URL-encoded as a query value. | 

### Return type

[**NewsletterDirectoryResponse**](NewsletterDirectoryResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SubscribeNewsletterLiveUpdates

> NewsletterLiveUpdatesResponse SubscribeNewsletterLiveUpdates(ctx).XDeviceId(xDeviceId).FollowNewsletterRequest(followNewsletterRequest).Execute()

Subscribe to newsletter live updates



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
	followNewsletterRequest := *openapiclient.NewFollowNewsletterRequest("120363024512399999@newsletter") // FollowNewsletterRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NewsletterAPI.SubscribeNewsletterLiveUpdates(context.Background()).XDeviceId(xDeviceId).FollowNewsletterRequest(followNewsletterRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NewsletterAPI.SubscribeNewsletterLiveUpdates``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SubscribeNewsletterLiveUpdates`: NewsletterLiveUpdatesResponse
	fmt.Fprintf(os.Stdout, "Response from `NewsletterAPI.SubscribeNewsletterLiveUpdates`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSubscribeNewsletterLiveUpdatesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **followNewsletterRequest** | [**FollowNewsletterRequest**](FollowNewsletterRequest.md) |  | 

### Return type

[**NewsletterLiveUpdatesResponse**](NewsletterLiveUpdatesResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UnfollowNewsletter

> GenericResponse UnfollowNewsletter(ctx).XDeviceId(xDeviceId).UnfollowNewsletterRequest(unfollowNewsletterRequest).Execute()

Unfollow newsletter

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
	unfollowNewsletterRequest := *openapiclient.NewUnfollowNewsletterRequest() // UnfollowNewsletterRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NewsletterAPI.UnfollowNewsletter(context.Background()).XDeviceId(xDeviceId).UnfollowNewsletterRequest(unfollowNewsletterRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NewsletterAPI.UnfollowNewsletter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UnfollowNewsletter`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `NewsletterAPI.UnfollowNewsletter`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUnfollowNewsletterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **unfollowNewsletterRequest** | [**UnfollowNewsletterRequest**](UnfollowNewsletterRequest.md) |  | 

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


## UnmuteNewsletter

> GenericResponse UnmuteNewsletter(ctx).FollowNewsletterRequest(followNewsletterRequest).XDeviceId(xDeviceId).Execute()

Unmute newsletter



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
	followNewsletterRequest := *openapiclient.NewFollowNewsletterRequest("120363024512399999@newsletter") // FollowNewsletterRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NewsletterAPI.UnmuteNewsletter(context.Background()).FollowNewsletterRequest(followNewsletterRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NewsletterAPI.UnmuteNewsletter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UnmuteNewsletter`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `NewsletterAPI.UnmuteNewsletter`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUnmuteNewsletterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **followNewsletterRequest** | [**FollowNewsletterRequest**](FollowNewsletterRequest.md) |  | 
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


## UnsubscribeNewsletterLiveUpdates

> GenericResponse UnsubscribeNewsletterLiveUpdates(ctx).NewsletterId(newsletterId).XDeviceId(xDeviceId).Execute()

Stop renewing newsletter live updates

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
	newsletterId := "120363024512399999@newsletter" // string | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NewsletterAPI.UnsubscribeNewsletterLiveUpdates(context.Background()).NewsletterId(newsletterId).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NewsletterAPI.UnsubscribeNewsletterLiveUpdates``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UnsubscribeNewsletterLiveUpdates`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `NewsletterAPI.UnsubscribeNewsletterLiveUpdates`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUnsubscribeNewsletterLiveUpdatesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **newsletterId** | **string** |  | 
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

