# ManageParticipantRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GroupId** | Pointer to **string** |  | [optional] 
**Participants** | Pointer to **[]string** |  | [optional] 
**SendInvite** | Pointer to **bool** | Add only (&#x60;POST /group/participants&#x60;). Send a private invite message to each participant whose privacy settings refuse the add. Other participant actions reject it. | [optional] [default to false]
**InviteCaption** | Pointer to **string** | Add only, and requires &#x60;send_invite&#x60;. Invite message text. Defaults to \&quot;You have been invited to join this WhatsApp group.\&quot; | [optional] 

## Methods

### NewManageParticipantRequest

`func NewManageParticipantRequest() *ManageParticipantRequest`

NewManageParticipantRequest instantiates a new ManageParticipantRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewManageParticipantRequestWithDefaults

`func NewManageParticipantRequestWithDefaults() *ManageParticipantRequest`

NewManageParticipantRequestWithDefaults instantiates a new ManageParticipantRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGroupId

`func (o *ManageParticipantRequest) GetGroupId() string`

GetGroupId returns the GroupId field if non-nil, zero value otherwise.

### GetGroupIdOk

`func (o *ManageParticipantRequest) GetGroupIdOk() (*string, bool)`

GetGroupIdOk returns a tuple with the GroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupId

`func (o *ManageParticipantRequest) SetGroupId(v string)`

SetGroupId sets GroupId field to given value.

### HasGroupId

`func (o *ManageParticipantRequest) HasGroupId() bool`

HasGroupId returns a boolean if a field has been set.

### GetParticipants

`func (o *ManageParticipantRequest) GetParticipants() []string`

GetParticipants returns the Participants field if non-nil, zero value otherwise.

### GetParticipantsOk

`func (o *ManageParticipantRequest) GetParticipantsOk() (*[]string, bool)`

GetParticipantsOk returns a tuple with the Participants field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParticipants

`func (o *ManageParticipantRequest) SetParticipants(v []string)`

SetParticipants sets Participants field to given value.

### HasParticipants

`func (o *ManageParticipantRequest) HasParticipants() bool`

HasParticipants returns a boolean if a field has been set.

### GetSendInvite

`func (o *ManageParticipantRequest) GetSendInvite() bool`

GetSendInvite returns the SendInvite field if non-nil, zero value otherwise.

### GetSendInviteOk

`func (o *ManageParticipantRequest) GetSendInviteOk() (*bool, bool)`

GetSendInviteOk returns a tuple with the SendInvite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSendInvite

`func (o *ManageParticipantRequest) SetSendInvite(v bool)`

SetSendInvite sets SendInvite field to given value.

### HasSendInvite

`func (o *ManageParticipantRequest) HasSendInvite() bool`

HasSendInvite returns a boolean if a field has been set.

### GetInviteCaption

`func (o *ManageParticipantRequest) GetInviteCaption() string`

GetInviteCaption returns the InviteCaption field if non-nil, zero value otherwise.

### GetInviteCaptionOk

`func (o *ManageParticipantRequest) GetInviteCaptionOk() (*string, bool)`

GetInviteCaptionOk returns a tuple with the InviteCaption field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInviteCaption

`func (o *ManageParticipantRequest) SetInviteCaption(v string)`

SetInviteCaption sets InviteCaption field to given value.

### HasInviteCaption

`func (o *ManageParticipantRequest) HasInviteCaption() bool`

HasInviteCaption returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


