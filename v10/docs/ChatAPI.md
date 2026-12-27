# \ChatAPI

All URIs are relative to *http://localhost:3000*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ArchiveChat**](ChatAPI.md#ArchiveChat) | **Post** /chat/{chat_jid}/archive | Archive or unarchive a chat
[**CreateLabel**](ChatAPI.md#CreateLabel) | **Post** /labels | Create a label
[**DeleteChat**](ChatAPI.md#DeleteChat) | **Post** /chat/{chat_jid}/delete | Delete a chat
[**DeleteLabel**](ChatAPI.md#DeleteLabel) | **Delete** /labels/{label_id} | Delete a label
[**GetChatMessages**](ChatAPI.md#GetChatMessages) | **Get** /chat/{chat_jid}/messages | Get messages from a specific chat
[**LabelChat**](ChatAPI.md#LabelChat) | **Post** /chat/{chat_jid}/label | Add or remove a label on a chat
[**ListChats**](ChatAPI.md#ListChats) | **Get** /chats | Get list of chats
[**ListLabels**](ChatAPI.md#ListLabels) | **Get** /labels | List labels
[**MarkChatAsRead**](ChatAPI.md#MarkChatAsRead) | **Post** /chat/{chat_jid}/read | Mark a chat as read or unread
[**MuteChat**](ChatAPI.md#MuteChat) | **Post** /chat/{chat_jid}/mute | Mute or unmute a chat
[**PinChat**](ChatAPI.md#PinChat) | **Post** /chat/{chat_jid}/pin | Pin or unpin a chat
[**RequestChatHistory**](ChatAPI.md#RequestChatHistory) | **Post** /chat/{chat_jid}/history | Request older chat history from the phone
[**SetDisappearingTimer**](ChatAPI.md#SetDisappearingTimer) | **Post** /chat/{chat_jid}/disappearing | Set disappearing messages timer
[**UpdateLabel**](ChatAPI.md#UpdateLabel) | **Patch** /labels/{label_id} | Rename or recolor a label



## ArchiveChat

> ArchiveChatResponse ArchiveChat(ctx, chatJid).XDeviceId(xDeviceId).ArchiveChatRequest(archiveChatRequest).Execute()

Archive or unarchive a chat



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
	chatJid := "6289685028129@s.whatsapp.net" // string | Chat JID (e.g., phone@s.whatsapp.net for individual or groupid@g.us for group). Percent-encoded values (e.g., groupid%40g.us) are accepted.
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	archiveChatRequest := *openapiclient.NewArchiveChatRequest(true) // ArchiveChatRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ChatAPI.ArchiveChat(context.Background(), chatJid).XDeviceId(xDeviceId).ArchiveChatRequest(archiveChatRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatAPI.ArchiveChat``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ArchiveChat`: ArchiveChatResponse
	fmt.Fprintf(os.Stdout, "Response from `ChatAPI.ArchiveChat`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**chatJid** | **string** | Chat JID (e.g., phone@s.whatsapp.net for individual or groupid@g.us for group). Percent-encoded values (e.g., groupid%40g.us) are accepted. | 

### Other Parameters

Other parameters are passed through a pointer to a apiArchiveChatRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **archiveChatRequest** | [**ArchiveChatRequest**](ArchiveChatRequest.md) |  | 

### Return type

[**ArchiveChatResponse**](ArchiveChatResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateLabel

> LabelResponse CreateLabel(ctx).CreateLabelRequest(createLabelRequest).XDeviceId(xDeviceId).Execute()

Create a label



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
	createLabelRequest := *openapiclient.NewCreateLabelRequest("VIP") // CreateLabelRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ChatAPI.CreateLabel(context.Background()).CreateLabelRequest(createLabelRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatAPI.CreateLabel``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateLabel`: LabelResponse
	fmt.Fprintf(os.Stdout, "Response from `ChatAPI.CreateLabel`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateLabelRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createLabelRequest** | [**CreateLabelRequest**](CreateLabelRequest.md) |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**LabelResponse**](LabelResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteChat

> GenericResponse DeleteChat(ctx, chatJid).XDeviceId(xDeviceId).Execute()

Delete a chat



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
	chatJid := "chatJid_example" // string | User, LID or group JID. Percent encoding is accepted.
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ChatAPI.DeleteChat(context.Background(), chatJid).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatAPI.DeleteChat``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteChat`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `ChatAPI.DeleteChat`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**chatJid** | **string** | User, LID or group JID. Percent encoding is accepted. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteChatRequest struct via the builder pattern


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


## DeleteLabel

> GenericResponse DeleteLabel(ctx, labelId).XDeviceId(xDeviceId).Execute()

Delete a label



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
	labelId := "5" // string | Label ID from GET /labels.
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ChatAPI.DeleteLabel(context.Background(), labelId).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatAPI.DeleteLabel``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteLabel`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `ChatAPI.DeleteLabel`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**labelId** | **string** | Label ID from GET /labels. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteLabelRequest struct via the builder pattern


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


## GetChatMessages

> ChatMessagesResponse GetChatMessages(ctx, chatJid).XDeviceId(xDeviceId).Limit(limit).Offset(offset).StartTime(startTime).EndTime(endTime).MediaOnly(mediaOnly).IsFromMe(isFromMe).Search(search).IncludeLabels(includeLabels).Execute()

Get messages from a specific chat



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
	chatJid := "6289685028129@s.whatsapp.net" // string | Chat JID (e.g., phone@s.whatsapp.net for individual or groupid@g.us for group). Percent-encoded values (e.g., groupid%40g.us) are accepted.
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	limit := int32(56) // int32 | Maximum number of matching items to return. (optional) (default to 25)
	offset := int64(789) // int64 | Number of matching items to skip. (optional) (default to 0)
	startTime := time.Now() // time.Time | Filter messages from this timestamp (ISO 8601 format) (optional)
	endTime := time.Now() // time.Time | Filter messages until this timestamp (ISO 8601 format) (optional)
	mediaOnly := true // bool | Set to `true` to return only messages with media, excluding call logs. Omit this filter or set it to `false` to include all message types. (optional) (default to false)
	isFromMe := true // bool | Set to `true` for sent messages or `false` for received messages. Omit this filter to include both. The filters apply together, so `media_only=true&is_from_me=false` returns only received media messages. (optional)
	search := "search_example" // string | Search messages by content text (optional)
	includeLabels := true // bool | Include label IDs in each chat or in chat_info. Off by default. Filtering by label_id does not enable this option. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ChatAPI.GetChatMessages(context.Background(), chatJid).XDeviceId(xDeviceId).Limit(limit).Offset(offset).StartTime(startTime).EndTime(endTime).MediaOnly(mediaOnly).IsFromMe(isFromMe).Search(search).IncludeLabels(includeLabels).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatAPI.GetChatMessages``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetChatMessages`: ChatMessagesResponse
	fmt.Fprintf(os.Stdout, "Response from `ChatAPI.GetChatMessages`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**chatJid** | **string** | Chat JID (e.g., phone@s.whatsapp.net for individual or groupid@g.us for group). Percent-encoded values (e.g., groupid%40g.us) are accepted. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetChatMessagesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **limit** | **int32** | Maximum number of matching items to return. | [default to 25]
 **offset** | **int64** | Number of matching items to skip. | [default to 0]
 **startTime** | **time.Time** | Filter messages from this timestamp (ISO 8601 format) | 
 **endTime** | **time.Time** | Filter messages until this timestamp (ISO 8601 format) | 
 **mediaOnly** | **bool** | Set to &#x60;true&#x60; to return only messages with media, excluding call logs. Omit this filter or set it to &#x60;false&#x60; to include all message types. | [default to false]
 **isFromMe** | **bool** | Set to &#x60;true&#x60; for sent messages or &#x60;false&#x60; for received messages. Omit this filter to include both. The filters apply together, so &#x60;media_only&#x3D;true&amp;is_from_me&#x3D;false&#x60; returns only received media messages. | 
 **search** | **string** | Search messages by content text | 
 **includeLabels** | **bool** | Include label IDs in each chat or in chat_info. Off by default. Filtering by label_id does not enable this option. | 

### Return type

[**ChatMessagesResponse**](ChatMessagesResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## LabelChat

> LabelChatResponse LabelChat(ctx, chatJid).LabelChatRequest(labelChatRequest).XDeviceId(xDeviceId).Execute()

Add or remove a label on a chat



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
	chatJid := "6289685028129@s.whatsapp.net" // string | Chat JID (e.g., phone@s.whatsapp.net for individual or groupid@g.us for group). Percent-encoded values (e.g., groupid%40g.us) are accepted.
	labelChatRequest := *openapiclient.NewLabelChatRequest("5", true) // LabelChatRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ChatAPI.LabelChat(context.Background(), chatJid).LabelChatRequest(labelChatRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatAPI.LabelChat``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `LabelChat`: LabelChatResponse
	fmt.Fprintf(os.Stdout, "Response from `ChatAPI.LabelChat`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**chatJid** | **string** | Chat JID (e.g., phone@s.whatsapp.net for individual or groupid@g.us for group). Percent-encoded values (e.g., groupid%40g.us) are accepted. | 

### Other Parameters

Other parameters are passed through a pointer to a apiLabelChatRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **labelChatRequest** | [**LabelChatRequest**](LabelChatRequest.md) |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**LabelChatResponse**](LabelChatResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListChats

> ChatListResponse ListChats(ctx).XDeviceId(xDeviceId).Limit(limit).Offset(offset).Search(search).HasMedia(hasMedia).Archived(archived).LabelId(labelId).IncludeLabels(includeLabels).Execute()

Get list of chats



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
	search := "search_example" // string | Search chats by name (optional)
	hasMedia := true // bool | Filter chats that contain media messages (optional) (default to false)
	archived := true // bool | Filter by archived status. true = archived only, false = non-archived only. Omit to return all chats. (optional)
	labelId := "labelId_example" // string | Only chats carrying this label (see GET /labels). Only chats already in chat storage are listed. (optional)
	includeLabels := true // bool | Include label IDs in each chat or in chat_info. Off by default. Filtering by label_id does not enable this option. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ChatAPI.ListChats(context.Background()).XDeviceId(xDeviceId).Limit(limit).Offset(offset).Search(search).HasMedia(hasMedia).Archived(archived).LabelId(labelId).IncludeLabels(includeLabels).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatAPI.ListChats``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListChats`: ChatListResponse
	fmt.Fprintf(os.Stdout, "Response from `ChatAPI.ListChats`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListChatsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **limit** | **int32** | Maximum number of matching items to return. | [default to 25]
 **offset** | **int64** | Number of matching items to skip. | [default to 0]
 **search** | **string** | Search chats by name | 
 **hasMedia** | **bool** | Filter chats that contain media messages | [default to false]
 **archived** | **bool** | Filter by archived status. true &#x3D; archived only, false &#x3D; non-archived only. Omit to return all chats. | 
 **labelId** | **string** | Only chats carrying this label (see GET /labels). Only chats already in chat storage are listed. | 
 **includeLabels** | **bool** | Include label IDs in each chat or in chat_info. Off by default. Filtering by label_id does not enable this option. | 

### Return type

[**ChatListResponse**](ChatListResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListLabels

> LabelListResponse ListLabels(ctx).XDeviceId(xDeviceId).Limit(limit).Offset(offset).Execute()

List labels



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
	resp, r, err := apiClient.ChatAPI.ListLabels(context.Background()).XDeviceId(xDeviceId).Limit(limit).Offset(offset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatAPI.ListLabels``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListLabels`: LabelListResponse
	fmt.Fprintf(os.Stdout, "Response from `ChatAPI.ListLabels`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListLabelsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **limit** | **int32** | Maximum number of matching items to return. Omit it or send 0 to return every item from &#x60;offset&#x60; onwards. | [default to 0]
 **offset** | **int64** | Number of matching items to skip. | [default to 0]

### Return type

[**LabelListResponse**](LabelListResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MarkChatAsRead

> MarkChatAsReadResponse MarkChatAsRead(ctx, chatJid).MarkChatAsReadRequest(markChatAsReadRequest).XDeviceId(xDeviceId).Execute()

Mark a chat as read or unread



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
	chatJid := "6289685028129@s.whatsapp.net" // string | Chat JID (e.g., phone@s.whatsapp.net for individual or groupid@g.us for group). Percent-encoded values (e.g., groupid%40g.us) are accepted.
	markChatAsReadRequest := *openapiclient.NewMarkChatAsReadRequest(false) // MarkChatAsReadRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ChatAPI.MarkChatAsRead(context.Background(), chatJid).MarkChatAsReadRequest(markChatAsReadRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatAPI.MarkChatAsRead``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MarkChatAsRead`: MarkChatAsReadResponse
	fmt.Fprintf(os.Stdout, "Response from `ChatAPI.MarkChatAsRead`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**chatJid** | **string** | Chat JID (e.g., phone@s.whatsapp.net for individual or groupid@g.us for group). Percent-encoded values (e.g., groupid%40g.us) are accepted. | 

### Other Parameters

Other parameters are passed through a pointer to a apiMarkChatAsReadRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **markChatAsReadRequest** | [**MarkChatAsReadRequest**](MarkChatAsReadRequest.md) |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**MarkChatAsReadResponse**](MarkChatAsReadResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MuteChat

> MuteChatResponse MuteChat(ctx, chatJid).MuteChatRequest(muteChatRequest).XDeviceId(xDeviceId).Execute()

Mute or unmute a chat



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
	chatJid := "6289685028129@s.whatsapp.net" // string | Chat JID (e.g., phone@s.whatsapp.net for individual or groupid@g.us for group). Percent-encoded values (e.g., groupid%40g.us) are accepted.
	muteChatRequest := *openapiclient.NewMuteChatRequest(true) // MuteChatRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ChatAPI.MuteChat(context.Background(), chatJid).MuteChatRequest(muteChatRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatAPI.MuteChat``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MuteChat`: MuteChatResponse
	fmt.Fprintf(os.Stdout, "Response from `ChatAPI.MuteChat`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**chatJid** | **string** | Chat JID (e.g., phone@s.whatsapp.net for individual or groupid@g.us for group). Percent-encoded values (e.g., groupid%40g.us) are accepted. | 

### Other Parameters

Other parameters are passed through a pointer to a apiMuteChatRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **muteChatRequest** | [**MuteChatRequest**](MuteChatRequest.md) |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**MuteChatResponse**](MuteChatResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PinChat

> PinChatResponse PinChat(ctx, chatJid).XDeviceId(xDeviceId).PinChatRequest(pinChatRequest).Execute()

Pin or unpin a chat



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
	chatJid := "6289685028129@s.whatsapp.net" // string | Chat JID (e.g., phone@s.whatsapp.net for individual or groupid@g.us for group). Percent-encoded values (e.g., groupid%40g.us) are accepted.
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	pinChatRequest := *openapiclient.NewPinChatRequest(true) // PinChatRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ChatAPI.PinChat(context.Background(), chatJid).XDeviceId(xDeviceId).PinChatRequest(pinChatRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatAPI.PinChat``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PinChat`: PinChatResponse
	fmt.Fprintf(os.Stdout, "Response from `ChatAPI.PinChat`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**chatJid** | **string** | Chat JID (e.g., phone@s.whatsapp.net for individual or groupid@g.us for group). Percent-encoded values (e.g., groupid%40g.us) are accepted. | 

### Other Parameters

Other parameters are passed through a pointer to a apiPinChatRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **pinChatRequest** | [**PinChatRequest**](PinChatRequest.md) |  | 

### Return type

[**PinChatResponse**](PinChatResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RequestChatHistory

> RequestChatHistoryResponse RequestChatHistory(ctx, chatJid).XDeviceId(xDeviceId).RequestChatHistoryRequest(requestChatHistoryRequest).Execute()

Request older chat history from the phone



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
	chatJid := "6289685028129@s.whatsapp.net" // string | Chat JID (e.g., phone@s.whatsapp.net for individual or groupid@g.us for group). Percent-encoded values (e.g., groupid%40g.us) are accepted.
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	requestChatHistoryRequest := *openapiclient.NewRequestChatHistoryRequest() // RequestChatHistoryRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ChatAPI.RequestChatHistory(context.Background(), chatJid).XDeviceId(xDeviceId).RequestChatHistoryRequest(requestChatHistoryRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatAPI.RequestChatHistory``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RequestChatHistory`: RequestChatHistoryResponse
	fmt.Fprintf(os.Stdout, "Response from `ChatAPI.RequestChatHistory`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**chatJid** | **string** | Chat JID (e.g., phone@s.whatsapp.net for individual or groupid@g.us for group). Percent-encoded values (e.g., groupid%40g.us) are accepted. | 

### Other Parameters

Other parameters are passed through a pointer to a apiRequestChatHistoryRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **requestChatHistoryRequest** | [**RequestChatHistoryRequest**](RequestChatHistoryRequest.md) |  | 

### Return type

[**RequestChatHistoryResponse**](RequestChatHistoryResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetDisappearingTimer

> SetDisappearingTimerResponse SetDisappearingTimer(ctx, chatJid).XDeviceId(xDeviceId).SetDisappearingTimerRequest(setDisappearingTimerRequest).Execute()

Set disappearing messages timer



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
	chatJid := "6289685028129@s.whatsapp.net" // string | Chat JID (e.g., phone@s.whatsapp.net for individual or groupid@g.us for group). Percent-encoded values (e.g., groupid%40g.us) are accepted.
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	setDisappearingTimerRequest := *openapiclient.NewSetDisappearingTimerRequest(int32(86400)) // SetDisappearingTimerRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ChatAPI.SetDisappearingTimer(context.Background(), chatJid).XDeviceId(xDeviceId).SetDisappearingTimerRequest(setDisappearingTimerRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatAPI.SetDisappearingTimer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetDisappearingTimer`: SetDisappearingTimerResponse
	fmt.Fprintf(os.Stdout, "Response from `ChatAPI.SetDisappearingTimer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**chatJid** | **string** | Chat JID (e.g., phone@s.whatsapp.net for individual or groupid@g.us for group). Percent-encoded values (e.g., groupid%40g.us) are accepted. | 

### Other Parameters

Other parameters are passed through a pointer to a apiSetDisappearingTimerRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **setDisappearingTimerRequest** | [**SetDisappearingTimerRequest**](SetDisappearingTimerRequest.md) |  | 

### Return type

[**SetDisappearingTimerResponse**](SetDisappearingTimerResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateLabel

> LabelResponse UpdateLabel(ctx, labelId).UpdateLabelRequest(updateLabelRequest).XDeviceId(xDeviceId).Execute()

Rename or recolor a label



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
	labelId := "5" // string | Label ID from GET /labels.
	updateLabelRequest := *openapiclient.NewUpdateLabelRequest() // UpdateLabelRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ChatAPI.UpdateLabel(context.Background(), labelId).UpdateLabelRequest(updateLabelRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChatAPI.UpdateLabel``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateLabel`: LabelResponse
	fmt.Fprintf(os.Stdout, "Response from `ChatAPI.UpdateLabel`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**labelId** | **string** | Label ID from GET /labels. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateLabelRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **updateLabelRequest** | [**UpdateLabelRequest**](UpdateLabelRequest.md) |  | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**LabelResponse**](LabelResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

