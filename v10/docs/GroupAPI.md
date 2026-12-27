# \GroupAPI

All URIs are relative to *http://localhost:3000*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AddParticipantToGroup**](GroupAPI.md#AddParticipantToGroup) | **Post** /group/participants | Adding more participants to group
[**ApproveGroupParticipantRequest**](GroupAPI.md#ApproveGroupParticipantRequest) | **Post** /group/participant-requests/approve | Approve participant request to join group
[**CreateGroup**](GroupAPI.md#CreateGroup) | **Post** /group | Create group and add participant
[**DemoteParticipantToMember**](GroupAPI.md#DemoteParticipantToMember) | **Post** /group/participants/demote | Demote participants to member
[**ExportGroupParticipants**](GroupAPI.md#ExportGroupParticipants) | **Get** /group/participants/export | Export all group participants as CSV
[**GetGroupInfoFromLink**](GroupAPI.md#GetGroupInfoFromLink) | **Get** /group/info-from-link | Get group information from invitation link
[**GetGroupParticipantRequests**](GroupAPI.md#GetGroupParticipantRequests) | **Get** /group/participant-requests | List pending requests to join a group
[**GetGroupParticipants**](GroupAPI.md#GetGroupParticipants) | **Get** /group/participants | List group participants
[**GroupInfo**](GroupAPI.md#GroupInfo) | **Get** /group/info | Group Info
[**GroupInviteLink**](GroupAPI.md#GroupInviteLink) | **Get** /group/invite-link | Group Invite Link
[**JoinGroupWithLink**](GroupAPI.md#JoinGroupWithLink) | **Post** /group/join-with-link | Join group with link
[**LeaveGroup**](GroupAPI.md#LeaveGroup) | **Post** /group/leave | Leave group
[**PromoteParticipantToAdmin**](GroupAPI.md#PromoteParticipantToAdmin) | **Post** /group/participants/promote | Promote participants to admin
[**RejectGroupParticipantRequest**](GroupAPI.md#RejectGroupParticipantRequest) | **Post** /group/participant-requests/reject | Reject participant request to join group
[**RemoveParticipantFromGroup**](GroupAPI.md#RemoveParticipantFromGroup) | **Post** /group/participants/remove | Remove participants from group
[**SetGroupAnnounce**](GroupAPI.md#SetGroupAnnounce) | **Post** /group/announce | Set group announce mode
[**SetGroupJoinApproval**](GroupAPI.md#SetGroupJoinApproval) | **Post** /group/join-approval | Set group join approval
[**SetGroupLocked**](GroupAPI.md#SetGroupLocked) | **Post** /group/locked | Set group locked status
[**SetGroupMemberAddMode**](GroupAPI.md#SetGroupMemberAddMode) | **Post** /group/member-add-mode | Set group member add mode
[**SetGroupName**](GroupAPI.md#SetGroupName) | **Post** /group/name | Set group name
[**SetGroupPhoto**](GroupAPI.md#SetGroupPhoto) | **Post** /group/photo | Set group photo
[**SetGroupTopic**](GroupAPI.md#SetGroupTopic) | **Post** /group/topic | Set group topic



## AddParticipantToGroup

> ManageParticipantResponse AddParticipantToGroup(ctx).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).ManageParticipantRequest(manageParticipantRequest).Execute()

Adding more participants to group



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
	manageParticipantRequest := *openapiclient.NewManageParticipantRequest() // ManageParticipantRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.AddParticipantToGroup(context.Background()).XDeviceId(xDeviceId).IdempotencyKey(idempotencyKey).ManageParticipantRequest(manageParticipantRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.AddParticipantToGroup``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddParticipantToGroup`: ManageParticipantResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.AddParticipantToGroup`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAddParticipantToGroupRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **idempotencyKey** | **string** | Omit this header or send it once. For compatibility, one empty value counts as omitted and identical nonempty values count as one key. Conflicting values or repeated empty headers return 400 INVALID_IDEMPOTENCY_KEY. Makes an immediate send safe to repeat. GOWA derives the WhatsApp message id from the key (1-255 printable ASCII characters) and the sending account, so a repeat with the same key returns the first send&#39;s &#x60;message_id&#x60; without sending again. The id is not the key itself. Reusing a key for a send to a different recipient within the 24-hour memory window returns 409 IDEMPOTENCY_KEY_REUSED. Remembered in memory for 24 hours and, with chat storage on, in the message history. For scheduled sends, the key is scoped to the device slot. Repeating the key for the same recipient returns the original &#x60;schedule_id&#x60; and times while the schedule is retained, even after a restart or cancellation. Changing the recipient returns 409 IDEMPOTENCY_KEY_REUSED. Use a fresh key for each new schedule.  | 
 **manageParticipantRequest** | [**ManageParticipantRequest**](ManageParticipantRequest.md) |  | 

### Return type

[**ManageParticipantResponse**](ManageParticipantResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ApproveGroupParticipantRequest

> GenericResponse ApproveGroupParticipantRequest(ctx).XDeviceId(xDeviceId).ApproveGroupParticipantRequestRequest(approveGroupParticipantRequestRequest).Execute()

Approve participant request to join group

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
	approveGroupParticipantRequestRequest := *openapiclient.NewApproveGroupParticipantRequestRequest("120363024512399999@g.us", []string{"Participants_example"}) // ApproveGroupParticipantRequestRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.ApproveGroupParticipantRequest(context.Background()).XDeviceId(xDeviceId).ApproveGroupParticipantRequestRequest(approveGroupParticipantRequestRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.ApproveGroupParticipantRequest``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApproveGroupParticipantRequest`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.ApproveGroupParticipantRequest`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApproveGroupParticipantRequestRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **approveGroupParticipantRequestRequest** | [**ApproveGroupParticipantRequestRequest**](ApproveGroupParticipantRequestRequest.md) |  | 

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


## CreateGroup

> CreateGroupResponse CreateGroup(ctx).XDeviceId(xDeviceId).CreateGroupRequest(createGroupRequest).Execute()

Create group and add participant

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
	createGroupRequest := *openapiclient.NewCreateGroupRequest() // CreateGroupRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.CreateGroup(context.Background()).XDeviceId(xDeviceId).CreateGroupRequest(createGroupRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.CreateGroup``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateGroup`: CreateGroupResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.CreateGroup`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateGroupRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **createGroupRequest** | [**CreateGroupRequest**](CreateGroupRequest.md) |  | 

### Return type

[**CreateGroupResponse**](CreateGroupResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DemoteParticipantToMember

> ManageParticipantResponse DemoteParticipantToMember(ctx).XDeviceId(xDeviceId).ManageParticipantRequest(manageParticipantRequest).Execute()

Demote participants to member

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
	manageParticipantRequest := *openapiclient.NewManageParticipantRequest() // ManageParticipantRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.DemoteParticipantToMember(context.Background()).XDeviceId(xDeviceId).ManageParticipantRequest(manageParticipantRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.DemoteParticipantToMember``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DemoteParticipantToMember`: ManageParticipantResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.DemoteParticipantToMember`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDemoteParticipantToMemberRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **manageParticipantRequest** | [**ManageParticipantRequest**](ManageParticipantRequest.md) |  | 

### Return type

[**ManageParticipantResponse**](ManageParticipantResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ExportGroupParticipants

> *os.File ExportGroupParticipants(ctx).GroupId(groupId).XDeviceId(xDeviceId).Execute()

Export all group participants as CSV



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
	groupId := "120363024512399999@g.us" // string | The group ID to export participants for
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.ExportGroupParticipants(context.Background()).GroupId(groupId).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.ExportGroupParticipants``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportGroupParticipants`: *os.File
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.ExportGroupParticipants`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiExportGroupParticipantsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **groupId** | **string** | The group ID to export participants for | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[***os.File**](*os.File.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: text/csv, application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGroupInfoFromLink

> GroupInfoFromLinkResponse GetGroupInfoFromLink(ctx).Link(link).XDeviceId(xDeviceId).Execute()

Get group information from invitation link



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
	link := "https://chat.whatsapp.com/whatsappKeyJoinGroup" // string | WhatsApp group invitation link
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.GetGroupInfoFromLink(context.Background()).Link(link).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.GetGroupInfoFromLink``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGroupInfoFromLink`: GroupInfoFromLinkResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.GetGroupInfoFromLink`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetGroupInfoFromLinkRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **link** | **string** | WhatsApp group invitation link | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 

### Return type

[**GroupInfoFromLinkResponse**](GroupInfoFromLinkResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGroupParticipantRequests

> GroupParticipantRequestListResponse GetGroupParticipantRequests(ctx).GroupId(groupId).XDeviceId(xDeviceId).Limit(limit).Offset(offset).Execute()

List pending requests to join a group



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
	groupId := "120363024512399999@g.us" // string | The group ID to get participant requests for
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	limit := int32(56) // int32 | Maximum number of matching items to return. Omit it or send 0 to return every item from `offset` onwards. (optional) (default to 0)
	offset := int64(789) // int64 | Number of matching items to skip. (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.GetGroupParticipantRequests(context.Background()).GroupId(groupId).XDeviceId(xDeviceId).Limit(limit).Offset(offset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.GetGroupParticipantRequests``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGroupParticipantRequests`: GroupParticipantRequestListResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.GetGroupParticipantRequests`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetGroupParticipantRequestsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **groupId** | **string** | The group ID to get participant requests for | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **limit** | **int32** | Maximum number of matching items to return. Omit it or send 0 to return every item from &#x60;offset&#x60; onwards. | [default to 0]
 **offset** | **int64** | Number of matching items to skip. | [default to 0]

### Return type

[**GroupParticipantRequestListResponse**](GroupParticipantRequestListResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGroupParticipants

> GroupParticipantsResponse GetGroupParticipants(ctx).GroupId(groupId).XDeviceId(xDeviceId).Limit(limit).Offset(offset).Execute()

List group participants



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
	groupId := "120363024512399999@g.us" // string | The group ID to fetch participants for
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	limit := int32(56) // int32 | Maximum number of matching items to return. Omit it or send 0 to return every item from `offset` onwards. (optional) (default to 0)
	offset := int64(789) // int64 | Number of matching items to skip. (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.GetGroupParticipants(context.Background()).GroupId(groupId).XDeviceId(xDeviceId).Limit(limit).Offset(offset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.GetGroupParticipants``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGroupParticipants`: GroupParticipantsResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.GetGroupParticipants`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetGroupParticipantsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **groupId** | **string** | The group ID to fetch participants for | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **limit** | **int32** | Maximum number of matching items to return. Omit it or send 0 to return every item from &#x60;offset&#x60; onwards. | [default to 0]
 **offset** | **int64** | Number of matching items to skip. | [default to 0]

### Return type

[**GroupParticipantsResponse**](GroupParticipantsResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GroupInfo

> GroupInfoResponse GroupInfo(ctx).XDeviceId(xDeviceId).GroupId(groupId).Execute()

Group Info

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
	groupId := "120363025982934543@g.us" // string | WhatsApp Group ID (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.GroupInfo(context.Background()).XDeviceId(xDeviceId).GroupId(groupId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.GroupInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GroupInfo`: GroupInfoResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.GroupInfo`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGroupInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **groupId** | **string** | WhatsApp Group ID | 

### Return type

[**GroupInfoResponse**](GroupInfoResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GroupInviteLink

> GetGroupInviteLinkResponse GroupInviteLink(ctx).GroupId(groupId).XDeviceId(xDeviceId).Reset(reset).Execute()

Group Invite Link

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
	groupId := "groupId_example" // string | WhatsApp Group ID
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	reset := false // bool | Reset existing invite link (optional) (default to false)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.GroupInviteLink(context.Background()).GroupId(groupId).XDeviceId(xDeviceId).Reset(reset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.GroupInviteLink``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GroupInviteLink`: GetGroupInviteLinkResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.GroupInviteLink`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGroupInviteLinkRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **groupId** | **string** | WhatsApp Group ID | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **reset** | **bool** | Reset existing invite link | [default to false]

### Return type

[**GetGroupInviteLinkResponse**](GetGroupInviteLinkResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## JoinGroupWithLink

> GenericResponse JoinGroupWithLink(ctx).XDeviceId(xDeviceId).JoinGroupWithLinkRequest(joinGroupWithLinkRequest).Execute()

Join group with link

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
	joinGroupWithLinkRequest := *openapiclient.NewJoinGroupWithLinkRequest() // JoinGroupWithLinkRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.JoinGroupWithLink(context.Background()).XDeviceId(xDeviceId).JoinGroupWithLinkRequest(joinGroupWithLinkRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.JoinGroupWithLink``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `JoinGroupWithLink`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.JoinGroupWithLink`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiJoinGroupWithLinkRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **joinGroupWithLinkRequest** | [**JoinGroupWithLinkRequest**](JoinGroupWithLinkRequest.md) |  | 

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


## LeaveGroup

> GenericResponse LeaveGroup(ctx).XDeviceId(xDeviceId).LeaveGroupRequest(leaveGroupRequest).Execute()

Leave group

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
	leaveGroupRequest := *openapiclient.NewLeaveGroupRequest() // LeaveGroupRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.LeaveGroup(context.Background()).XDeviceId(xDeviceId).LeaveGroupRequest(leaveGroupRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.LeaveGroup``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `LeaveGroup`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.LeaveGroup`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiLeaveGroupRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **leaveGroupRequest** | [**LeaveGroupRequest**](LeaveGroupRequest.md) |  | 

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


## PromoteParticipantToAdmin

> ManageParticipantResponse PromoteParticipantToAdmin(ctx).XDeviceId(xDeviceId).ManageParticipantRequest(manageParticipantRequest).Execute()

Promote participants to admin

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
	manageParticipantRequest := *openapiclient.NewManageParticipantRequest() // ManageParticipantRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.PromoteParticipantToAdmin(context.Background()).XDeviceId(xDeviceId).ManageParticipantRequest(manageParticipantRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.PromoteParticipantToAdmin``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PromoteParticipantToAdmin`: ManageParticipantResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.PromoteParticipantToAdmin`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPromoteParticipantToAdminRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **manageParticipantRequest** | [**ManageParticipantRequest**](ManageParticipantRequest.md) |  | 

### Return type

[**ManageParticipantResponse**](ManageParticipantResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RejectGroupParticipantRequest

> GenericResponse RejectGroupParticipantRequest(ctx).XDeviceId(xDeviceId).RejectGroupParticipantRequestRequest(rejectGroupParticipantRequestRequest).Execute()

Reject participant request to join group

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
	rejectGroupParticipantRequestRequest := *openapiclient.NewRejectGroupParticipantRequestRequest("120363024512399999@g.us", []string{"Participants_example"}) // RejectGroupParticipantRequestRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.RejectGroupParticipantRequest(context.Background()).XDeviceId(xDeviceId).RejectGroupParticipantRequestRequest(rejectGroupParticipantRequestRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.RejectGroupParticipantRequest``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RejectGroupParticipantRequest`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.RejectGroupParticipantRequest`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiRejectGroupParticipantRequestRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **rejectGroupParticipantRequestRequest** | [**RejectGroupParticipantRequestRequest**](RejectGroupParticipantRequestRequest.md) |  | 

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


## RemoveParticipantFromGroup

> ManageParticipantResponse RemoveParticipantFromGroup(ctx).XDeviceId(xDeviceId).ManageParticipantRequest(manageParticipantRequest).Execute()

Remove participants from group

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
	manageParticipantRequest := *openapiclient.NewManageParticipantRequest() // ManageParticipantRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.RemoveParticipantFromGroup(context.Background()).XDeviceId(xDeviceId).ManageParticipantRequest(manageParticipantRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.RemoveParticipantFromGroup``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RemoveParticipantFromGroup`: ManageParticipantResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.RemoveParticipantFromGroup`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiRemoveParticipantFromGroupRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **manageParticipantRequest** | [**ManageParticipantRequest**](ManageParticipantRequest.md) |  | 

### Return type

[**ManageParticipantResponse**](ManageParticipantResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetGroupAnnounce

> GenericResponse SetGroupAnnounce(ctx).XDeviceId(xDeviceId).SetGroupAnnounceRequest(setGroupAnnounceRequest).Execute()

Set group announce mode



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
	setGroupAnnounceRequest := *openapiclient.NewSetGroupAnnounceRequest("120363024512399999@g.us", true) // SetGroupAnnounceRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.SetGroupAnnounce(context.Background()).XDeviceId(xDeviceId).SetGroupAnnounceRequest(setGroupAnnounceRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.SetGroupAnnounce``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetGroupAnnounce`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.SetGroupAnnounce`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetGroupAnnounceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **setGroupAnnounceRequest** | [**SetGroupAnnounceRequest**](SetGroupAnnounceRequest.md) |  | 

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


## SetGroupJoinApproval

> GenericResponse SetGroupJoinApproval(ctx).SetGroupJoinApprovalRequest(setGroupJoinApprovalRequest).XDeviceId(xDeviceId).Execute()

Set group join approval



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
	setGroupJoinApprovalRequest := *openapiclient.NewSetGroupJoinApprovalRequest("120363024512399999@g.us", true) // SetGroupJoinApprovalRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.SetGroupJoinApproval(context.Background()).SetGroupJoinApprovalRequest(setGroupJoinApprovalRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.SetGroupJoinApproval``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetGroupJoinApproval`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.SetGroupJoinApproval`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetGroupJoinApprovalRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setGroupJoinApprovalRequest** | [**SetGroupJoinApprovalRequest**](SetGroupJoinApprovalRequest.md) |  | 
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


## SetGroupLocked

> GenericResponse SetGroupLocked(ctx).XDeviceId(xDeviceId).SetGroupLockedRequest(setGroupLockedRequest).Execute()

Set group locked status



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
	setGroupLockedRequest := *openapiclient.NewSetGroupLockedRequest("120363024512399999@g.us", true) // SetGroupLockedRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.SetGroupLocked(context.Background()).XDeviceId(xDeviceId).SetGroupLockedRequest(setGroupLockedRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.SetGroupLocked``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetGroupLocked`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.SetGroupLocked`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetGroupLockedRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **setGroupLockedRequest** | [**SetGroupLockedRequest**](SetGroupLockedRequest.md) |  | 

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


## SetGroupMemberAddMode

> GenericResponse SetGroupMemberAddMode(ctx).SetGroupMemberAddModeRequest(setGroupMemberAddModeRequest).XDeviceId(xDeviceId).Execute()

Set group member add mode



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
	setGroupMemberAddModeRequest := *openapiclient.NewSetGroupMemberAddModeRequest("120363024512399999@g.us", "admin_add") // SetGroupMemberAddModeRequest | 
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.SetGroupMemberAddMode(context.Background()).SetGroupMemberAddModeRequest(setGroupMemberAddModeRequest).XDeviceId(xDeviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.SetGroupMemberAddMode``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetGroupMemberAddMode`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.SetGroupMemberAddMode`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetGroupMemberAddModeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setGroupMemberAddModeRequest** | [**SetGroupMemberAddModeRequest**](SetGroupMemberAddModeRequest.md) |  | 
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


## SetGroupName

> GenericResponse SetGroupName(ctx).XDeviceId(xDeviceId).SetGroupNameRequest(setGroupNameRequest).Execute()

Set group name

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
	setGroupNameRequest := *openapiclient.NewSetGroupNameRequest("120363024512399999@g.us", "New Group Name") // SetGroupNameRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.SetGroupName(context.Background()).XDeviceId(xDeviceId).SetGroupNameRequest(setGroupNameRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.SetGroupName``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetGroupName`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.SetGroupName`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetGroupNameRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **setGroupNameRequest** | [**SetGroupNameRequest**](SetGroupNameRequest.md) |  | 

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


## SetGroupPhoto

> SetGroupPhotoResponse SetGroupPhoto(ctx).GroupId(groupId).XDeviceId(xDeviceId).Photo(photo).Execute()

Set group photo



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
	groupId := "groupId_example" // string | The group ID
	xDeviceId := "my-device-id" // string | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the `device_id` query parameter. Use `%20` for a space and `%2B` for a plus in both the header and query. A raw `+` in the header means a space on existing REST routes and a literal plus on `/send/blasts` and its subroutes. Query strings always interpret a raw `+` as a space.  (optional)
	photo := os.NewFile(1234, "some_file") // *os.File | Group photo to upload (JPEG format recommended). Leave empty to remove photo. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.SetGroupPhoto(context.Background()).GroupId(groupId).XDeviceId(xDeviceId).Photo(photo).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.SetGroupPhoto``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetGroupPhoto`: SetGroupPhotoResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.SetGroupPhoto`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetGroupPhotoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **groupId** | **string** | The group ID | 
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **photo** | ***os.File** | Group photo to upload (JPEG format recommended). Leave empty to remove photo. | 

### Return type

[**SetGroupPhotoResponse**](SetGroupPhotoResponse.md)

### Authorization

[basicAuth](../README.md#basicAuth), [deviceBearer](../README.md#deviceBearer)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetGroupTopic

> GenericResponse SetGroupTopic(ctx).XDeviceId(xDeviceId).SetGroupTopicRequest(setGroupTopicRequest).Execute()

Set group topic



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
	setGroupTopicRequest := *openapiclient.NewSetGroupTopicRequest("120363024512399999@g.us") // SetGroupTopicRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GroupAPI.SetGroupTopic(context.Background()).XDeviceId(xDeviceId).SetGroupTopicRequest(setGroupTopicRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GroupAPI.SetGroupTopic``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetGroupTopic`: GenericResponse
	fmt.Fprintf(os.Stdout, "Response from `GroupAPI.SetGroupTopic`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetGroupTopicRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xDeviceId** | **string** | Device API keys select their slot automatically. Explicit selectors must resolve to that slot. For Basic Auth, specify a device when multiple devices are registered. The only registered device is the default. The header takes precedence over the &#x60;device_id&#x60; query parameter. Use &#x60;%20&#x60; for a space and &#x60;%2B&#x60; for a plus in both the header and query. A raw &#x60;+&#x60; in the header means a space on existing REST routes and a literal plus on &#x60;/send/blasts&#x60; and its subroutes. Query strings always interpret a raw &#x60;+&#x60; as a space.  | 
 **setGroupTopicRequest** | [**SetGroupTopicRequest**](SetGroupTopicRequest.md) |  | 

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

