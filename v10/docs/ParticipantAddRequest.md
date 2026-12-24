# ParticipantAddRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**InviteSent** | **bool** | True when GOWA sent the invite message because the request set &#x60;send_invite&#x60;. | 
**InviteMessageId** | Pointer to **string** |  | [optional] 
**InviteError** | Pointer to **string** | Why the invite message could not be sent. | [optional] 

## Methods

### NewParticipantAddRequest

`func NewParticipantAddRequest(inviteSent bool, ) *ParticipantAddRequest`

NewParticipantAddRequest instantiates a new ParticipantAddRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewParticipantAddRequestWithDefaults

`func NewParticipantAddRequestWithDefaults() *ParticipantAddRequest`

NewParticipantAddRequestWithDefaults instantiates a new ParticipantAddRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInviteSent

`func (o *ParticipantAddRequest) GetInviteSent() bool`

GetInviteSent returns the InviteSent field if non-nil, zero value otherwise.

### GetInviteSentOk

`func (o *ParticipantAddRequest) GetInviteSentOk() (*bool, bool)`

GetInviteSentOk returns a tuple with the InviteSent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInviteSent

`func (o *ParticipantAddRequest) SetInviteSent(v bool)`

SetInviteSent sets InviteSent field to given value.


### GetInviteMessageId

`func (o *ParticipantAddRequest) GetInviteMessageId() string`

GetInviteMessageId returns the InviteMessageId field if non-nil, zero value otherwise.

### GetInviteMessageIdOk

`func (o *ParticipantAddRequest) GetInviteMessageIdOk() (*string, bool)`

GetInviteMessageIdOk returns a tuple with the InviteMessageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInviteMessageId

`func (o *ParticipantAddRequest) SetInviteMessageId(v string)`

SetInviteMessageId sets InviteMessageId field to given value.

### HasInviteMessageId

`func (o *ParticipantAddRequest) HasInviteMessageId() bool`

HasInviteMessageId returns a boolean if a field has been set.

### GetInviteError

`func (o *ParticipantAddRequest) GetInviteError() string`

GetInviteError returns the InviteError field if non-nil, zero value otherwise.

### GetInviteErrorOk

`func (o *ParticipantAddRequest) GetInviteErrorOk() (*string, bool)`

GetInviteErrorOk returns a tuple with the InviteError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInviteError

`func (o *ParticipantAddRequest) SetInviteError(v string)`

SetInviteError sets InviteError field to given value.

### HasInviteError

`func (o *ParticipantAddRequest) HasInviteError() bool`

HasInviteError returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


